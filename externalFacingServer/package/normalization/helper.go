package normalization

import (
	"path/filepath"
	"slices"
	"strings"
)

func normalizeAll(values []string, normalize func(string) string) []string {
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = normalize(value)
		if !slices.Contains(normalized, value) {
			normalized = append(normalized, value)
		}
	}
	return normalized
}

func isLocalPath(remote string) bool {
	return filepath.IsAbs(remote) || strings.HasPrefix(remote, "/") || strings.HasPrefix(remote, ".")
}

func withScheme(remote string) string {
	if strings.Contains(remote, "://") {
		return remote
	}
	host, repositoryPath, found := strings.Cut(remote, ":")
	if found && !strings.Contains(host, "/") {
		return "ssh://" + host + "/" + strings.TrimPrefix(repositoryPath, "/")
	}
	return "https://" + remote
}
