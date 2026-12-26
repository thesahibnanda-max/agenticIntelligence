package utils

import "strings"

func ReplaceAllPatterns(text string, pattern string, replaceWith string) string {
	if pattern == "" {
		return text
	}
	return strings.ReplaceAll(text, pattern, replaceWith)
}
