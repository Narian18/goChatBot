package chat

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"goChatBot/shared"

	"github.com/ollama/ollama/api"
)

func chatToOllama(messages []api.Message, client *api.Client) (updatedMessages []api.Message, err error) {
	req := &api.ChatRequest{
		Model:    "gemma3",
		Messages: messages,
		// Stream *bool `json:"stream,omitempty"`
		// Tools `json:"tools,omitempty"`
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var fullResponse string
	callback := func(resp api.ChatResponse) error {
		fullResponse += resp.Message.Content
		fmt.Print(resp.Message.Content)
		return nil
	}

	err = client.Chat(ctx, req, callback)
	if err != nil {
		return
	}

	updatedMessages = append(messages, api.Message{Role: "assistant", Content: fullResponse})
	return
}

func Chat(messages []api.Message) error {
	for {
		fmt.Print("> ")

		reader := bufio.NewReader(os.Stdin)
		prompt, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		fmt.Println()

		prompt = strings.TrimSpace(prompt)
		if prompt == "bye" {
			return nil
		}

		messages = append(messages, api.Message{Role: "user", Content: prompt})

		client := shared.GetOllamaClient()
		messages, err = chatToOllama(messages, client)
		fmt.Print("\n\n")

		if err != nil {
			return err
		}
	}
}
