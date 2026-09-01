// Package tokens provides token counting and cost estimation utilities.
package tokens

import (
	"fmt"

	"github.com/pkoukk/tiktoken-go"
)

// TokenCount returns the number of tokens in text using the configured
// tokenizer encoding.
func TokenCount(text string) (int, error) {
	const (
		encoding = "o200k_base" // Tokenizer for gpt-4o, gpt-4.1, and gpt-4.5
	)
	tke, err := tiktoken.GetEncoding(encoding)
	if err != nil {
		return -1, fmt.Errorf("get %s encoding: %w", encoding, err)
	}

	tokens := tke.Encode(text, nil, nil)
	return len(tokens), nil
}
