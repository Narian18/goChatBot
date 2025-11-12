//go:build mage
// +build mage

package main

import (
	"bufio"
	"fmt"
	"goChatBot/chat"
	"goChatBot/chunk"
	"goChatBot/vector"
	"os"
	"strings"

	"github.com/ollama/ollama/api"
)

var indexName = "test_1"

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

func RustBot() {
	greeting := "Ask me a question about Rust"
    fmt.Println()
    fmt.Println(greeting)
    fmt.Println(strings.Repeat("=", len(greeting)))
    fmt.Println()

	messages := []api.Message{}
	chat.ChatKnowledge(messages)
}

func Vector() {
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

func LoadKB() {
	allFiles, err := os.ReadDir("kb")
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, dirEntry := range allFiles {
		isKnowledge := dirEntry.Type().IsRegular() && dirEntry.Name()[(len(dirEntry.Name())-3):] == ".md"
		if !isKnowledge {
			continue
		}

		fmt.Println(dirEntry)
		fullPath := fmt.Sprintf("kb/%s", dirEntry.Name()) //"%s/%s", os.Getwd(), dirEntry.Name())
		fileBytes, err := os.ReadFile(fullPath)
		if err != nil {
			fmt.Println(err)
			return
		}
		fileContent := string(fileBytes)

		chunkedDocument := chunk.ChunkMarkdownByHeadings(fileContent, 1)

		for _, chunkedDoc := range chunkedDocument {
			if err := vector.SaveEmbedding(indexName, chunkedDoc ); err != nil {
				fmt.Println(err)
				return
			}
		}
	}
}

func Chunk() {
	s := `
# Heading 1
adsfgh wertyu utreadsf ghjjkhugytrse adsfdgfh gjhyftdrswe wers dtyfuguyftdrsea dfxgcht.

## Heading 2
ash adfhd raluieh grfuiaeor gailbuar asfjbsfk  etoh e. asdjas asoidj sadpo! ajsbdlasofas
asdsuifgas asfigais fas. uasidhsiafa? asiugdsauoifh   sa asdas.

# Heading 1
adsfgh wertyu utreadsf ghjjkhugytrse adsfdgfh gjhyftdrswe wers dtyfuguyftdrsea dfxgcht.

| name | value |
|------|-------|
| one  | 1     |
| two  | 2     |

	`

	chunks := chunk.ChunkTextPreservingSentences(s)
	for i, c := range chunks {
		fmt.Printf("%d : %s\n", i, c)
	}
}
