package ignore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
)

type List struct {
	Directories   []string `json:"directories"`
	GitRemoteURLs []string `json:"git_remote_urls"`
	homeDirectory string
}

func Load(path string, homeDirectory string) (List, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return List{homeDirectory: homeDirectory}, nil
	}
	if err != nil {
		return List{}, fmt.Errorf("read ignore list: %w", err)
	}
	list, err := utils.FromStringOrByteArrayToObject[List](content)
	if err != nil {
		return List{}, fmt.Errorf("decode ignore list %s: %w", path, err)
	}
	list.homeDirectory = homeDirectory
	for i, directory := range list.Directories {
		directory = strings.TrimSpace(directory)
		if directory == "~" || strings.HasPrefix(directory, "~/") || strings.HasPrefix(directory, `~\`) {
			directory = filepath.Join(homeDirectory, directory[1:])
		}
		if !filepath.IsAbs(directory) {
			return List{}, fmt.Errorf("ignore list %s: folder %q must be a full path", path, list.Directories[i])
		}
		list.Directories[i] = filepath.Clean(directory)
	}
	for i, remote := range list.GitRemoteURLs {
		normalized := normalizeRemote(remote)
		if normalized == "" {
			return List{}, fmt.Errorf("ignore list %s: git remote %q is not valid", path, remote)
		}
		list.GitRemoteURLs[i] = normalized
	}
	return list, nil
}

func (l List) HasDirectory(directory string) bool {
	if directory == "" {
		return false
	}
	candidates := []string{l.comparable(filepath.Clean(directory))}
	if target, err := filepath.EvalSymlinks(directory); err == nil {
		candidates = append(candidates, l.comparable(target))
	}
	for _, ignored := range l.Directories {
		roots := []string{l.comparable(ignored)}
		if target, err := filepath.EvalSymlinks(ignored); err == nil {
			roots = append(roots, l.comparable(target))
		}
		for _, root := range roots {
			if slices.ContainsFunc(candidates, func(candidate string) bool {
				return candidate == root || strings.HasPrefix(candidate, strings.TrimSuffix(root, "/")+"/")
			}) {
				return true
			}
		}
	}
	return false
}

func (l List) HasRemote(remotes []string) bool {
	return slices.ContainsFunc(remotes, func(remote string) bool {
		normalized := normalizeRemote(remote)
		return slices.ContainsFunc(l.GitRemoteURLs, func(ignored string) bool {
			return normalized == ignored || strings.HasPrefix(normalized, ignored+"/")
		})
	})
}

func (l List) IsMentionedIn(text string) bool {
	text = l.comparable(strings.ReplaceAll(text, `\\`, `\`))
	home := l.comparable(l.homeDirectory)
	for _, ignored := range l.Directories {
		root := l.comparable(ignored)
		spellings := []string{root}
		if rest, isInside := strings.CutPrefix(root, home+"/"); isInside {
			spellings = append(spellings, "~/"+rest, l.comparable("$HOME/")+rest, l.comparable("${HOME}/")+rest)
		}
		if slices.ContainsFunc(spellings, func(spelling string) bool { return containsPath(text, spelling) }) {
			return true
		}
	}
	return false
}

func (l List) comparable(path string) string {
	if runtime.GOOS == "windows" {
		path = strings.ReplaceAll(path, `\`, "/")
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		path = strings.ToLower(path)
	}
	return path
}
