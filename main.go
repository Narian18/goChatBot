package main

import (
	"fmt"
	"goChatBot/chat"

	"github.com/ollama/ollama/api"
)

func main() {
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
