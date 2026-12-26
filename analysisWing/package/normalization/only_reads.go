package normalization

import (
	"path"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"mvdan.cc/sh/v3/syntax"
)

var (
	readingPrograms = newSet("awk", "basename", "cat", "cut", "date", "df", "diff", "dirname", "du", "egrep", "fgrep", "file", "find", "grep", "head", "jq", "less", "ls", "md5", "nl", "pwd", "readlink", "realpath", "rg", "sed", "shasum", "sha256sum", "sort", "stat", "strings", "tail", "tr", "tree", "type", "uniq", "wc", "whence", "which", "xxd")

	harmlessSetupPrograms = newSet(":", "[", "cd", "echo", "exit", "false", "popd", "printf", "pushd", "read", "set", "test", "true")

	readingGitCommands = newSet("blame", "describe", "diff", "grep", "log", "ls-files", "ls-tree", "rev-parse", "shortlog", "show", "status")
)

func OnlyReads(eventType enums.Type, input map[string]interface{}) bool {
	switch eventType {
	case enums.FileReadType, enums.DirectoryReadType:
		return true
	case enums.CLICallType:
		return onlyReadingCommands(firstText(input, "command"))
	}
	return false
}

func onlyReadingCommands(command string) bool {
	file := parseCommand(command)
	if file == nil {
		return false
	}
	hasRead, isSafe := false, true
	syntax.Walk(file, func(node syntax.Node) bool {
		switch node := node.(type) {
		case *syntax.CallExpr:
			if len(node.Args) == 0 {
				return true
			}
			program := path.Base(node.Args[0].Lit())
			switch {
			case contains(harmlessSetupPrograms, program):
			case isReadingCall(program, node.Args[1:]):
				hasRead = true
			default:
				isSafe = false
			}
		case *syntax.Redirect:
			isWriting := !slices.Contains([]syntax.RedirOperator{syntax.RdrIn, syntax.DplIn, syntax.DplOut, syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc}, node.Op)
			if isWriting && (node.Word == nil || node.Word.Lit() != "/dev/null") {
				isSafe = false
			}
		case *syntax.FuncDecl:
			isSafe = false
		}
		return isSafe
	})
	return hasRead && isSafe
}

func isReadingCall(program string, arguments []*syntax.Word) bool {
	if program == "git" {
		return len(arguments) > 0 && contains(readingGitCommands, arguments[0].Lit())
	}
	if !contains(readingPrograms, program) {
		return false
	}
	for _, argument := range arguments {
		literal := argument.Lit()
		switch program {
		case "sed":
			if strings.HasPrefix(literal, "-i") || strings.HasPrefix(literal, "--in-place") {
				return false
			}
		case "find":
			if slices.Contains([]string{"-delete", "-exec", "-execdir", "-ok", "-okdir", "-fprint", "-fprintf"}, literal) {
				return false
			}
		case "sort":
			if strings.HasPrefix(literal, "-o") || strings.HasPrefix(literal, "--output") {
				return false
			}
		}
	}
	return true
}
