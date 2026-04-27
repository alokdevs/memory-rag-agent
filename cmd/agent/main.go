package main

import (
	"log"
	"memory-rag-agent/internal/agent"
)

func main() {

	a, err := agent.New()
	if err != nil {
		log.Fatal(err)
	}

	a.Run()
}
