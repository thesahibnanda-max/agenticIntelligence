package normalization

import (
	"net/url"
	"path/filepath"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

func Text(value string) string {
	return strings.TrimSpace(value)
}

func ProjectName(name string) string {
	return strings.NewReplacer(" ", "", "-", "", "_", "", ".", "").Replace(strings.ToLower(Text(name)))
}

func Directory(directory string) string {
	directory = Text(directory)
	if directory == "" {
		return ""
	}
	return filepath.Clean(directory)
}

func Directories(directories []string) []string {
	return normalizeAll(directories, Directory)
}

func GitRemoteURL(remote string) string {
	remote = Text(remote)
	if remote == "" || isLocalPath(remote) {
		return Directory(remote)
	}
	parsed, err := url.Parse(withScheme(remote))
	if err != nil {
		return ""
	}
	if parsed.Hostname() == "" {
		return Directory(parsed.Path)
	}
	repositoryPath := strings.TrimSuffix(strings.Trim(parsed.Path, "/"), ".git")
	return strings.ToLower(parsed.Hostname() + "/" + repositoryPath)
}

func GitRemoteURLs(remotes []string) []string {
	return normalizeAll(remotes, GitRemoteURL)
}

func Timestamp(timestamp string) string {
	timestamp = Text(timestamp)
	parsed, err := utils.ParseTimestamp(timestamp)
	if err != nil {
		return timestamp
	}
	return parsed
}
