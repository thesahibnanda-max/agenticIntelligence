package normalization

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
	"mvdan.cc/sh/v3/syntax"
)

const maxCommandNames = 5

var (
	programPattern    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._+-]{0,63}$`)
	subcommandPattern = regexp.MustCompile(`^[a-z][a-z0-9:._-]{0,63}$`)
	durationPattern   = regexp.MustCompile(`^[0-9.]+[smhd]?$`)

	setupPrograms = newSet(".", ":", "[", "alias", "cd", "echo", "exit", "false", "popd", "printf", "pushd", "read", "return", "set", "shift", "shopt", "sleep", "source", "test", "trap", "true", "ulimit", "umask", "unalias", "unset", "wait")

	wrapperPrograms = newSet("builtin", "command", "env", "exec", "nice", "nohup", "sudo", "timeout")

	programsWithSubcommands = newSet("apt", "apt-get", "brew", "bun", "cargo", "docker", "dotnet", "gh", "git", "go", "gradle", "helm", "kubectl", "make", "mvn", "npm", "pip", "pip3", "pnpm", "poetry", "rustup", "swift", "systemctl", "terraform", "uv", "yarn")

	subcommandsWithSubcommands = newSet("bun run", "docker compose", "gh issue", "gh pr", "gh run", "go mod", "npm run", "pnpm run", "poetry run", "uv run", "yarn run")
)

func newSet(values ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}

func contains(set map[string]struct{}, value string) bool {
	_, ok := set[value]
	return ok
}

func hashOf(value interface{}) (string, error) {
	data, err := utils.FromObjectToStringOrByteArray[interface{}, []byte](value)
	if err != nil {
		return "", fmt.Errorf("encode value: %w", err)
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

func firstText(values map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if value, ok := values[key].(string); ok && Text(value) != "" {
			return Text(value)
		}
	}
	return ""
}

func parseCommand(command string) *syntax.File {
	for _, language := range []syntax.LangVariant{syntax.LangBash, syntax.LangZsh} {
		file, err := syntax.NewParser(syntax.Variant(language)).Parse(strings.NewReader(command), "")
		if err == nil {
			return file
		}
	}
	return nil
}

func commandNames(root syntax.Node, includeSetup bool) []string {
	var names []string
	syntax.Walk(root, func(node syntax.Node) bool {
		switch node := node.(type) {
		case *syntax.CallExpr:
			if name := callName(node.Args, includeSetup); name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
			return false
		case *syntax.BinaryCmd:
			if node.Op != syntax.Pipe && node.Op != syntax.PipeAll {
				return true
			}
			piped := commandNames(node.X, includeSetup)
			if len(piped) == 0 {
				piped = commandNames(node.Y, includeSetup)
			}
			for _, name := range piped {
				if !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
			return false
		case *syntax.Redirect, *syntax.CmdSubst, *syntax.ProcSubst, *syntax.FuncDecl, *syntax.DeclClause, *syntax.TestClause:
			return false
		}
		return true
	})
	return names
}

func callName(words []*syntax.Word, includeSetup bool) string {
	if len(words) == 0 {
		return ""
	}
	program := path.Base(words[0].Lit())
	if contains(setupPrograms, program) && !includeSetup {
		return ""
	}
	if contains(wrapperPrograms, program) {
		if wrapped := wrappedWords(words[1:]); wrapped != nil {
			return callName(wrapped, includeSetup)
		}
		return program
	}
	if !programPattern.MatchString(program) {
		return ""
	}

	if strings.HasPrefix(program, "python") && len(words) > 2 && words[1].Lit() == "-m" && subcommandPattern.MatchString(words[2].Lit()) {
		return program + " -m " + words[2].Lit()
	}
	if !contains(programsWithSubcommands, program) || len(words) < 2 || !subcommandPattern.MatchString(words[1].Lit()) {
		return program
	}
	name := program + " " + words[1].Lit()
	if !contains(subcommandsWithSubcommands, name) || len(words) < 3 || !subcommandPattern.MatchString(words[2].Lit()) {
		return name
	}
	return name + " " + words[2].Lit()
}

func wrappedWords(words []*syntax.Word) []*syntax.Word {
	for i, word := range words {
		literal := word.Lit()
		if literal == "" || strings.HasPrefix(literal, "-") {
			return nil
		}
		if !strings.Contains(literal, "=") && !durationPattern.MatchString(literal) {
			return words[i:]
		}
	}
	return nil
}
