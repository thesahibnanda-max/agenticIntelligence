package normalization

import "strings"

func Text(value string) string {
	return strings.TrimSpace(value)
}
