package shared

import (
	"net/http"
	"net/url"

	"github.com/ollama/ollama/api"
)

var client *api.Client = nil

func GetOllamaClient() *api.Client {
	if client != nil {
		return client
	}

	httpClient := &http.Client{}
	ollamaURL := &url.URL{Scheme: "http", Host: "localhost:11434"}

	return api.NewClient(ollamaURL, httpClient)
}
