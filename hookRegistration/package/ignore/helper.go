package ignore

import (
	"net/url"
	"strings"
	"unicode"
)

func normalizeRemote(remote string) string {
	remote = strings.TrimSpace(remote)
	if remote == "" {
		return ""
	}
	if !strings.Contains(remote, "://") {
		host, repositoryPath, found := strings.Cut(remote, ":")
		if found && !strings.Contains(host, "/") {
			remote = "ssh://" + host + "/" + strings.TrimPrefix(repositoryPath, "/")
		} else {
			remote = "https://" + remote
		}
	}
	parsed, err := url.Parse(remote)
	if err != nil || parsed.Hostname() == "" {
		return ""
	}
	return strings.ToLower(strings.TrimSuffix(parsed.Hostname()+"/"+strings.TrimSuffix(strings.Trim(parsed.Path, "/"), ".git"), "/"))
}

func containsPath(text string, path string) bool {
	for offset := 0; ; {
		index := strings.Index(text[offset:], path)
		if index < 0 {
			return false
		}
		offset += index + len(path)
		next := text[offset:]
		if next == "" || !isNameCharacter(rune(next[0])) {
			return true
		}
	}
}

func isNameCharacter(character rune) bool {
	return unicode.IsLetter(character) || unicode.IsDigit(character) || strings.ContainsRune("-_.", character) || character >= 0x80
}
