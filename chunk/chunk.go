// Package chunk handles chunking markdown documents, first recursively on heading levels (i.e. on document structure), then by text size
package chunk

import (
	"strings"
)

// ToDo: Get these into the environment (i.e. a config)
var tokenTarget = 600
var maxTokens = 2000
var sentenceEnders = []string{
	". ",
	"? ",
	"! ",
	".\n",
	"?\n",
	"!\n",
	".\n ",
	"?\n ",
	"!\n ",
	". \n",
	"? \n",
	"! \n",
}

// isEndOfSentence Naive check for the punctuation mark and a space after (to avoid catching e.g "3.1" accidentally)
func isEndOfSentence(word string) bool {
	for _, ender := range sentenceEnders {
		if strings.HasSuffix(word, ender) {
			return true
		}
	}

	return false
}

// checkForTable Returns -1 if no table, otherwise returns the index of the end of the table
func checkForTable(chunk string, remaining []string) int {
	if !strings.Contains(chunk, "|\n") { // No table in the chunk at all
		return -1
	}

	for idx, textSplit := range remaining {
		if textSplit == "|\n\n" {
			return idx
		}
	}

	return -1
}

// ChunkTextPreservingSentences splits the text into chunks of `TOKEN_TARGET` tokens, making sure not to break the middle of a sentence, keep tables intact
// FIXME: This will break if the table exceeds 2048 tokens. A proper strategy has to actually break up tables if you can't split them
//
//	eg:
//	 1. Attempt to complete the table in the chunk
//	 2. If you can't complete the table in the chunk, end the chunk before the table and add the table separately
//	 3. If the table itself is longer than the token limit, split the table by a newline once you get past the TOKEN_TARGET
//	You should be able to do 2 and 3 in the same function, something like `chunk_table(words: list[str], chunks: ChunksList, starting_markdown: str | None = None)`
func ChunkTextPreservingSentences(text string) (chunks []string) {
	// ToDo: Overlap a bit. Somehow...
	var b strings.Builder
	wordCount := 0
	tableEndIdx := -1

	// hack to force splits on "\n" as well as whitespace, without losing the \n in the chunk
	text = strings.ReplaceAll(text, "\n", "\n ")
	splitText := strings.Split(text, " ")
	for idx, word := range splitText {
		// Accumulates words into the string builder `b` until we exceed the tokenTarget. Once the target is exceeded, we wait for the end of a
		//  sentence / end of a table (if in a table), and then end the chunk (emptying `b` and the wordCount to start accumulating the next chunk)
		word = word + " "
		wordCount++

		b.WriteString(word)

		if wordCount >= maxTokens {
			// failsafe: cannot exceed the token embedding token limit else information loss
			chunks = append(chunks, b.String())
			b.Reset()
			wordCount = 0
		} else if tableEndIdx >= 0 {
			// If we are in a table, we need to keep going until we finish
			tableEndIdx--
		} else if (wordCount > tokenTarget) && isEndOfSentence(word) {
			tableEndIdx = checkForTable(b.String(), splitText[idx:])
			if tableEndIdx < 0 {
				// No table, we can cleanly break off here. Otherwise, need to continue consuming words until the table is complete
				chunks = append(chunks, b.String())
				b.Reset()
				wordCount = 0
			}
		}
	}
	// Last chunk - otherwise small blocks of text would be left empty since they never match either condition in the above loop
	if lastChunk := b.String(); len(lastChunk) > 0 {
		chunks = append(chunks, lastChunk)
	}

	return
}

// ChunkMarkdownByHeadings chunks the markdown into blocks under heading, recursively
// 1. Split into H1s
// 2. If that chunk is too large, split into H2s
// 3. Apply recursively until the chunk size is less than TOKEN_TARGET
// 4. If we bottom-out on headings (i.e. H6), then we need to fall back to paragraph-based / sentence based chunking
func ChunkMarkdownByHeadings(documentText string, headingLevel int) (chunks []string) {
	if len(documentText) == 0 {
		return
	}

	delimiter := "\n" + strings.Repeat("#", headingLevel) + " "
	splitByHeadings := strings.SplitSeq(documentText, delimiter)
	for block := range splitByHeadings {
		if len(block) == 0 {
			continue
		} else if strings.Count(block, " ") > tokenTarget {
			// If the chunk at this heading level is too large, drop down to the next heading level, and keep going until the chunk is smaller
			//  Note that markdown bottoms-out at h6, so if it's still too large, break up the paragraph
			if headingLevel > 6 {
				innerChunk := ChunkTextPreservingSentences(block)
				return append(chunks, innerChunk...)
			} else {
				innerChunk := ChunkMarkdownByHeadings(block, headingLevel+1)
				return append(chunks, innerChunk...)
			}
		}

		if !strings.HasSuffix(block, delimiter) {
			// We have to add the delimiter back on because `split` drops it
			block = delimiter + block
		}

		chunks = append(chunks, block)
	}
	if len(chunks) == 0 {
		chunks = append(chunks, documentText)
	}

	return
}
