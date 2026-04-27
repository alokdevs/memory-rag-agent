package mcp

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ToolDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type InvokeRequest struct {
	Tool  string `json:"tool"`
	Input string `json:"input"`
}

var Tools = []ToolDefinition{
	{
		Name:        "calculator",
		Description: "adds two numbers",
	},
}

func listTools(
	w http.ResponseWriter,
	r *http.Request,
) {
	json.NewEncoder(w).
		Encode(Tools)
}

func invoke(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req InvokeRequest
	json.NewDecoder(
		r.Body,
	).Decode(&req)
	if req.Tool == "calculator" {
		var a, b int
		fmt.Sscanf(
			req.Input,
			"%d+%d",
			&a,
			&b,
		)
		result := a + b
		json.NewEncoder(w).Encode(
			map[string]string{
				"result": fmt.Sprint(result),
			},
		)
		return
	}
	http.Error(
		w,
		"unknown tool",
		400,
	)
}

func StartServer() {
	http.HandleFunc(
		"/tools",
		listTools,
	)
	http.HandleFunc(
		"/invoke",
		invoke,
	)
	fmt.Println(
		"MCP server on :8080",
	)
	http.ListenAndServe(
		":8080",
		nil,
	)
}
