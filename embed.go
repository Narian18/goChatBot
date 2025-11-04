package main

import (
	"context"
	"time"

	"github.com/ollama/ollama/api"
)

func sendEmbedRequest(text string) (embedding []float32, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	request := &api.EmbedRequest{
		Model: "embeddinggemma",
		Input: text,
	}

	client := GetOllamaClient()
	embedResp, err := client.Embed(ctx, request)
	if err != nil {
		return 
	}

	embedding = embedResp.Embeddings[0]

	return 
}
