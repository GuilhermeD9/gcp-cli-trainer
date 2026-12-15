package validator

import (
	"fmt"
	"strings"
	"unicode"
)

// Tokenize splits a shell-like command line into tokens, supporting single quotes,
// double quotes, and backslash escapes.
func Tokenize(input string) ([]string, error) {
	trimmed := strings.TrimSpace(input)
	// Strip an accidental leading shell prompt like "$ gcloud ..."
	if strings.HasPrefix(trimmed, "$ ") {
		trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "$ "))
	}
	if trimmed == "" {
		return nil, nil
	}

	var tokens []string
	var cur strings.Builder
	inToken := false
	var quote rune

	runes := []rune(trimmed)
	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if quote != 0 {
			if r == '\\' && quote == '"' && i+1 < len(runes) {
				next := runes[i+1]
				if next == '"' || next == '\\' {
					cur.WriteRune(next)
					i++
					continue
				}
			}
			if r == quote {
				quote = 0
				continue
			}
			cur.WriteRune(r)
			continue
		}

		switch {
		case r == '\'' || r == '"':
			quote = r
			inToken = true
		case r == '\\' && i+1 < len(runes):
			next := runes[i+1]
			if next == '\n' {
				i++
				continue
			}
			cur.WriteRune(next)
			inToken = true
			i++
		case unicode.IsSpace(r):
			if inToken {
				tokens = append(tokens, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteRune(r)
			inToken = true
		}
	}

	if quote != 0 {
		return nil, fmt.Errorf("aspas (%c) não foram fechadas no comando", quote)
	}
	if inToken {
		tokens = append(tokens, cur.String())
	}
	return tokens, nil
}
