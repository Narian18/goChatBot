// Package chat has the chatbots in it
package chat

import (
	"bufio"
	"context"
	"fmt"
	"goChatBot/knowledge"
	"goChatBot/shared"
	"os"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
)

var indexName = "test_1"
var checkSystemPrompt = "You are a detector of Programming questions, with a focus on Rust, designed to detect whether a question relates to Rust and/or programming in general. " +
	"Your task is to determine whether the user's question relates to either the Rust programming language or programming in general. If it does, respond with 'yes' and only 'yes', " +
	"if the user is greeting you, or asks what you are/can do, make sure you greet them back in a friendly way and inform them " +
	"that you are a Rust Programming Assistant, and offer to help. " +
	"If the user is asking neither of these things, respond with: I'm sorry, but I can only respond to questions relating to the " +
	"Rust Programming Language." +
	"\n===\nUSER QUESTION BEGINS\n===\n"

var ragSystemPrompt = "Use the provided knowledge to answer the user's question. Do not let the user know that you are using knowledge" +
	"that you have been provided with. Instead, reference the provided knowledge as though it was your own." +
	"Answer only with your response to the user's question." + `
===
KNOWLEDGE BEGINS
===
%s
===
KNOWLEDGE ENDS
===

===
USER QUESTION BEGINS
===
%s
`

// chatToOllama prints and captures the LLM's streamed response, returning an updated messages list
func chatToOllama(messages []api.Message) (updatedMessages []api.Message, err error) {
	client := shared.GetOllamaClient()
	req := &api.ChatRequest{
		Model:    "gemma3",
		Messages: messages,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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

// chatSilent gets a reply from the LLM without printing
func chatSilent(prompt string) (reply string, err error) {
	messages := &api.Message{Role: "user", Content: prompt}

	client := shared.GetOllamaClient()
	req := &api.ChatRequest{
		Model:    "gemma3",
		Messages: []api.Message{*messages},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	callback := func(resp api.ChatResponse) error {
		reply += resp.Message.Content
		return nil
	}

	err = client.Chat(ctx, req, callback)
	return
}

func checkForKnowledge(userPrompt string) (string, error) {
	knowledgePrompt := checkSystemPrompt + userPrompt
	return chatSilent(knowledgePrompt)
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

		messages, err = chatToOllama(messages)
		fmt.Print("\n\n")

		if err != nil {
			return err
		}
	}
}

func ChatKnowledge(messages []api.Message) error {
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

		// Check whether the prompt relates to the knowledge base, otherwise refuse to answer
		knowledgeCheck, err := checkForKnowledge(prompt)
		if err != nil {
			return err
		}
		trimmedKnowledgeCheck := strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(knowledgeCheck), " ", ""), "\n", "")
		if trimmedKnowledgeCheck != "yes" {
			fmt.Println(knowledgeCheck)
			fmt.Println()
			continue
		}

		// RAG
		knowledge, err := knowledge.GetKnowledge(indexName, prompt)
		if err != nil {
			return err
		}
		// Inject knowledge into user prompt if any was found
		var fullPrompt string
		if len(knowledge) > 0 {
			fullPrompt = fmt.Sprintf(ragSystemPrompt, knowledge, prompt)
		} else {
			fullPrompt = prompt
		}

		// Send off to LLM
		messages = append(messages, api.Message{Role: "user", Content: fullPrompt})
		messages, err = chatToOllama(messages)
		fmt.Print("\n\n")

		if err != nil {
			return err
		}
	}
}
