package embed

import (
	"context"
	"fmt"
	"math"
	"time"
	"goChatBot/shared"

	"github.com/ollama/ollama/api"
)

func SendEmbedRequest(text string) (embedding []float32, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	request := &api.EmbedRequest{
		Model: "embeddinggemma",
		Input: text,
	}

	client := shared.GetOllamaClient()
	embedResp, err := client.Embed(ctx, request)
	if err != nil {
		return
	}

	embedding = embedResp.Embeddings[0]

	return
}

func cosineSimilarity(text1 string, text2 string) (result float64, err error) {
	embed1, err := SendEmbedRequest(text1)
	if err != nil {
		return
	}
	embed2, err := SendEmbedRequest(text2)
	if err != nil {
		return
	}

	var dot, norm1, norm2 float32
	for i, val1 := range embed1 {
		dot += val1 * embed2[i]
		norm1 += val1 * val1
		norm2 += embed2[i] * embed2[i]
	}

	if (norm1 == 0) || (norm2 == 0) {
		err = fmt.Errorf("got zero length norm for one of the arguments")
		return
	}

	result = float64(dot) / (math.Sqrt(float64(norm1)) * math.Sqrt(float64(norm2)))
	return
}
