package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"memory-rag-agent/internal/llm"
	"memory-rag-agent/internal/mcp"
	"memory-rag-agent/internal/memory"
	"memory-rag-agent/internal/rag"
	"memory-rag-agent/internal/token"
	"memory-rag-agent/internal/tools"
)

//---------------------------------------------------------
// Interfaces
//---------------------------------------------------------

type LLM interface {
	Generate(string) (string, error)
}

//---------------------------------------------------------
// Planner Decision Schema
//---------------------------------------------------------

type Decision struct {
	Type      string `json:"type"`
	ToolName  string `json:"tool"`
	ToolInput string `json:"tool_input"`
	Final     string `json:"final"`
}

//---------------------------------------------------------
// Agent
//---------------------------------------------------------

type Agent struct {
	llm        LLM
	memory     *memory.ShortTermMemory
	summarizer *memory.Summarizer
	tokenMgr   *token.Manager
	retriever  *rag.Retriever
	tools      *tools.Registry
}

//---------------------------------------------------------
// Constructor
//---------------------------------------------------------

func New() (*Agent, error) {
	model := llm.NewOllama()
	
	memSize := 10
	if sizeStr := os.Getenv("MEMORY_SIZE"); sizeStr != "" {
		if size, err := strconv.Atoi(sizeStr); err == nil {
			memSize = size
		}
	}
	mem := memory.NewShortTermMemory(memSize)
	
	summarizer := memory.NewSummarizer()
	
	tokenBudget := 3000
	if budgetStr := os.Getenv("TOKEN_BUDGET"); budgetStr != "" {
		if budget, err := strconv.Atoi(budgetStr); err == nil {
			tokenBudget = budget
		}
	}
	tokenMgr := token.New(tokenBudget)
	
	docs := `
Retrieval Augmented Generation combines retrieval with generation.

Embeddings convert text into vectors.

Cosine similarity is used for nearest neighbor matching.

Chunking splits large documents into searchable pieces.
`

	retriever := rag.NewRetriever(docs)
	toolRegistry := tools.NewRegistry()
	return &Agent{
		llm:        model,
		memory:     mem,
		summarizer: summarizer,
		tokenMgr:   tokenMgr,
		retriever:  retriever,
		tools:      toolRegistry,
	}, nil
}

//---------------------------------------------------------
// Run Agent Loop
//---------------------------------------------------------

func (a *Agent) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		input := scanner.Text()
		a.memory.Add("user", input)
		// Scratchpad holds observations from tools
		scratchpad := ""
		// Iteration cap prevents runaway agents
		for step := 0; step < 5; step++ {
			decision, err := a.plan(
				input,
				scratchpad,
			)
			if err != nil {
				fmt.Println("planner error:", err)
				break
			}
			fmt.Printf(
				"Step %d decision: %+v\n",
				step+1,
				*decision,
			)
			switch decision.Type {
			case "tool":
				tool, ok := a.tools.Get(
					decision.ToolName,
				)
				if !ok {
					fmt.Println("unknown tool")
					break
				}
				client := mcp.NewClient()
				result, _ :=
					client.Invoke(
						decision.ToolName,
						decision.ToolInput,
					)
				if err != nil {
					fmt.Println(err)
					break
				}
				observation :=
					"Tool " +
						decision.ToolName +
						" returned " +
						result

				fmt.Println(observation)
				scratchpad += observation + "\n"
				continue

			case "final":
				fmt.Println(decision.Final)
				a.memory.Add(
					"assistant",
					decision.Final,
				)
				goto DONE

			default:
				fmt.Println("unknown decision type")
				goto DONE
			}
		}

	DONE:
	}
}

//---------------------------------------------------------
// Planner
//---------------------------------------------------------

func (a *Agent) plan(
	input string,
	scratchpad string,
) (*Decision, error) {

	resp, err := a.llm.Generate(
		plannerPrompt(
			input,
			scratchpad,
		),
	)
	if err != nil {
		return nil, err
	}
	fmt.Println("Raw planner output:")
	fmt.Println(resp)
	// crude cleanup for models that wrap JSON
	resp = extractJSON(resp)

	var d Decision
	err = json.Unmarshal(
		[]byte(resp),
		&d,
	)

	if err != nil {
		return nil, err
	}

	return &d, nil
}

//---------------------------------------------------------
// Planner Prompt
//---------------------------------------------------------

func plannerPrompt(
	userInput string,
	scratchpad string,
) string {

	return `You are an AI agent.

Available tools:
1 calculator -> for arithmetic like 2+2

Decide next action.

Return ONLY JSON.

If a tool is needed:
{
  "type":"tool",
  "tool":"calculator",
  "tool_input":"2+2"
}

If finished:
{
  "type":"final",
  "final":"your answer"
}

Previous observations:
` + scratchpad + `

User request:
` + userInput
}

//---------------------------------------------------------
// Helper Prompt Builder (for non-tool answers / RAG)
//---------------------------------------------------------

func (a *Agent) buildPrompt(input string) string {

	contexts := a.retriever.Retrieve(
		input,
		3,
	)

	var b strings.Builder
	b.WriteString(
		"Use provided context.\n\nContext:\n",
	)
	for _, c := range contexts {
		b.WriteString("- ")
		b.WriteString(c)
		b.WriteString("\n")
	}
	b.WriteString("\nRecent Conversation:\n")

	for _, msg := range a.memory.History() {
		b.WriteString(msg.Role)
		b.WriteString(": ")
		b.WriteString(msg.Content)
		b.WriteString("\n")
	}

	prompt := b.String()
	if a.tokenMgr.ExceedsBudget(prompt) {
		a.summarizer.Update(
			a.memory.History(),
		)
	}
	return prompt
}

//---------------------------------------------------------
// JSON Cleanup Helper
//---------------------------------------------------------

func extractJSON(s string) string {

	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}

	return s
}
