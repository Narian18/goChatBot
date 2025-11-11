//go:build mage
// +build mage

package main

import (
	"bufio"
	"fmt"
	"goChatBot/chat"
	"goChatBot/vector"
	"os"

	"github.com/ollama/ollama/api"
)

func Chatbot() {
	fmt.Println("Chat to AI - \"bye\" to quit")
	fmt.Println("==========")

	messages := []api.Message{}
	if err := chat.Chat(messages); err != nil {
		fmt.Println(err)
	}

	fmt.Println()
	fmt.Println("========")
	fmt.Println("Bye!")
	fmt.Println()
}

func Vector() {
	indexName := "test_1"
	// vector.CreateIndex(indexName)

	fmt.Println()
	fmt.Println("Look for a match in the vector store:")
	fmt.Print("> ")
	reader := bufio.NewReader(os.Stdin)
	userInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
		return
	}

	response, err := vector.SemanticSearch(indexName, userInput, 1)
	if err != nil {
		fmt.Printf("Failed: %s\n", err)
	} else {
		for _, hit := range response.Hits.Hits {
			if hit.Score > 0.6 {
				fmt.Printf("Your match: %s | Score: %f\n", hit.Source.Chunk, hit.Score)
			}
		}
	}

	fmt.Println()
}
