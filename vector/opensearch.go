package vector

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"goChatBot/embed"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go"
	"github.com/opensearch-project/opensearch-go/opensearchapi"
)

type OpensearchVectorEmbedding struct {
	Embedding []float32 `json:"embedding"`
	Chunk     string    `json:"chunk"`
}

type OpensearchVectorSearchResponse struct {
	Hits OpensearchVectorHits `json:"hits"`
}

type OpensearchVectorHits struct {
	Hits []OpensearchVectorHit `json:"hits"`
}

type OpensearchVectorHit struct {
	Score  float64                   `json:"_score"`
	Source OpensearchVectorEmbedding `json:"_source"`
}

var _client *opensearch.Client

func GetOpensearchClient() (client *opensearch.Client, err error) {
	client = _client
	if client == nil {
		client, err = opensearch.NewClient(opensearch.Config{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
			Addresses: []string{"http://localhost:9200"},
			Username:  "admin",
			Password:  "admin",
		})
		if err != nil {
			return
		}
		_client = client
	}

	return
}

func CreateIndex(name string) (err error) {
	// Considering whether this should a type that gets marshalled. This makes me a bit uncomfortable
	indexSettings := strings.NewReader(`{
		"settings": {"index.knn": true},
        "mappings": {
            "properties": {
                "embedding": {
                    "type": "knn_vector",
                    "dimension": 768,
                    "method": {
                        "name": "hnsw",
                        "space_type": "cosinesimil"
                    }
                },
                "chunk": {"type": "text"}
            }
        }
	}`)

	req := &opensearchapi.IndicesCreateRequest{
		Index: name,
		Body:  indexSettings,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := GetOpensearchClient()
	if err != nil {
		return
	}

	resp, err := req.Do(ctx, client)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return
}

// SaveDocument saves a document (json object) into the given index (table)
//
// "index" [noun] = { The top level "container" of "units" } ~= Table
// "document" = json object ~= SQL Row
// "index" [verb] = add to the index[noun]
//
// index_name: Name of the index to save the new document into
// document: The json object to be saved
func SaveDocument(indexName string, document io.Reader) (err error) {
	client, err := GetOpensearchClient()
	if err != nil {
		return
	}

	req := &opensearchapi.IndexRequest{
		Index:   indexName,
		Body:    document,
		Refresh: "true",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := req.Do(ctx, client)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	return
}

func SaveEmbedding(indexName string, text string) (err error) {
	embedding, err := embed.SendEmbedRequest(text)
	if err != nil {
		return
	}

	vectorPayload := &OpensearchVectorEmbedding{Embedding: embedding, Chunk: text}
	jsonPayload, err := json.Marshal(vectorPayload)
	if err != nil {
		return
	}

	document := bytes.NewReader(jsonPayload)
	err = SaveDocument(indexName, document)

	return
}

func SemanticSearch(indexName string, originalText string, numHits int) (searchResult OpensearchVectorSearchResponse, err error) {
	client, err := GetOpensearchClient()
	if err != nil {
		return
	}

	embedding, err := embed.SendEmbedRequest(originalText)
	if err != nil {
		return
	}

	query := map[string]interface{}{
		"size": numHits,
		"query": map[string]interface{}{
			"knn": map[string]interface{}{
				"embedding": map[string]interface{}{
					"vector": embedding,
					"k":      numHits,
				},
			},
		},
	}
	jsonQuery, err := json.Marshal(query)
	if err != nil {
		return
	}
	reqBody := bytes.NewReader(jsonQuery)

	req := &opensearchapi.SearchRequest{
		Index: []string{indexName},
		Body:  reqBody,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := req.Do(ctx, client)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&searchResult)

	return
}
