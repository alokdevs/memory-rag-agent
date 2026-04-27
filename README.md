# Memory-Augmented RAG Agent

A sophisticated AI agent built in Go that combines Retrieval-Augmented Generation (RAG) with short-term memory management, tool integration via MCP (Model Context Protocol), and intelligent planning capabilities.

## 🚀 Features

- **Memory Management**: Short-term memory with summarization for efficient context handling
- **RAG Integration**: Semantic search using embeddings and cosine similarity for document retrieval
- **Tool Registry**: Extensible tool system with MCP client for external integrations
- **Intelligent Planning**: LLM-powered decision making for tool usage and response generation
- **Token Management**: Smart token budgeting to prevent context overflow
- **Ollama Integration**: Local LLM support for privacy and performance

## 🏗️ Architecture

The agent follows a modular architecture:

- **Agent Core**: Main orchestration logic with planning loop
- **Memory System**: Short-term memory with automatic summarization
- **RAG Engine**: Document chunking, embeddings, and retrieval
- **Tool Registry**: MCP-based tool invocation system
- **LLM Interface**: Abstraction layer for different LLM providers
- **Token Manager**: Context window management and optimization

## 🛠️ Tech Stack

- **Language**: Go 1.26.2
- **LLM**: Ollama (Llama 3)
- **Embeddings**: Cosine similarity-based vector search
- **Protocol**: Model Context Protocol (MCP)
- **Memory**: Custom short-term memory with summarization

## 📦 Installation

### Prerequisites

- Go 1.26.2 or later
- Ollama installed and running locally
- Llama 3 model pulled in Ollama

### Setup

1. Clone the repository:
```bash
git clone https://github.com/yourusername/memory-rag-agent.git
cd memory-rag-agent
```

2. Install dependencies:
```bash
go mod download
```

3. Ensure Ollama is running:
```bash
ollama serve
```

4. Pull the required model:
```bash
ollama pull llama3
```

## 🚀 Usage

Run the agent:

```bash
go run cmd/agent/main.go
```

The agent will start an interactive session. You can ask questions or request calculations:

```
> What is 15 + 27?
Step 1 decision: {Type:tool ToolName:calculator ToolInput:15+27}
Tool calculator returned 42
Step 2 decision: {Type:final Final:15 + 27 equals 42}
42
> Tell me about retrieval augmented generation
Step 1 decision: {Type:final Final:Retrieval Augmented Generation combines retrieval with generation. It enhances language models by retrieving relevant information from a knowledge base before generating responses.}
Retrieval Augmented Generation combines retrieval with generation. It enhances language models by retrieving relevant information from a knowledge base before generating responses.
```

## 🔧 Configuration

The agent uses sensible defaults but can be configured through environment variables:

```bash
# Ollama configuration
OLLAMA_URL=http://localhost:11434/api/generate
OLLAMA_MODEL=llama3

# Memory settings
MEMORY_SIZE=10
TOKEN_BUDGET=3000
```

## 🧠 How It Works

1. **Input Processing**: User input is added to short-term memory
2. **Planning**: LLM analyzes the request and decides whether to use tools or provide a direct answer
3. **Tool Execution**: If tools are needed, MCP client invokes them and collects results
4. **Context Retrieval**: RAG system retrieves relevant information from the knowledge base
5. **Response Generation**: LLM generates the final answer using retrieved context and tool results
6. **Memory Management**: Conversation history is maintained and summarized as needed

## 🛠️ Available Tools

- **Calculator**: Performs arithmetic operations

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 📞 Contact

For questions or collaboration opportunities, feel free to reach out!

---

*Built with ❤️ in Go for efficient, local AI agent development*</content>
<parameter name="filePath">/home/alok_rai/projects/memory-rag-agent/README.md