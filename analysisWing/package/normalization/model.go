package normalization

import (
	"regexp"
	"strings"
)

var (
	modelVariantPattern = regexp.MustCompile(`\[[^\]]*\]$`)
	modelReleasePattern = regexp.MustCompile(`(-v\d+(:\d+)*|-latest|-\d{8})$`)
)

func ModelName(name string) string {
	name = strings.ToLower(Text(name))
	if strings.HasPrefix(name, "<") {
		return ""
	}
	name = Text(modelVariantPattern.ReplaceAllString(name, ""))
	if start := strings.LastIndex(name, "claude-"); start > 0 {
		name = name[start:]
	}
	name, _, _ = strings.Cut(name, "@")
	for {
		shorter := modelReleasePattern.ReplaceAllString(name, "")
		if shorter == name {
			return name
		}
		name = shorter
	}
}
