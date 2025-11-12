// Package knowledge for getting information from the knowledge base based on the user's prompt
package knowledge

import (
	"goChatBot/vector"
	"strings"
)

var minimumSimilarity = 0.6

func GetKnowledge(indexName string, userPrompt string) (knowledge string, err error) {
	search, err := vector.SemanticSearch(
		indexName,
		userPrompt,
		6, // 6 works out to 6 * ~600 = 3600 tokens. Should manage without clipping
	)
	if err != nil {
		return
	}

	var b strings.Builder
	for _, hit := range search.Hits.Hits {
		if hit.Score > minimumSimilarity {
			b.WriteString(hit.Source.Chunk + "\n\n")
		}
	}
	knowledge = b.String()

	return
}
