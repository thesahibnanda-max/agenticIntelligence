package normalization

import (
	"net/url"
	"path/filepath"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

func Text(value string) string {
	return strings.TrimSpace(value)
}

func Path(path string, workingDirectory string) string {
	path = Text(path)
	if path == "" {
		return ""
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(Text(workingDirectory), path)
	}
	return filepath.Clean(path)
}

func Host(address string) string {
	parsed, err := url.Parse(Text(address))
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}

func CommandName(command string) string {
	file := parseCommand(command)
	if file == nil {
		return ""
	}
	names := commandNames(file, false)
	if len(names) == 0 {
		names = commandNames(file, true)
		names = names[:min(len(names), 1)]
	}
	if len(names) > maxCommandNames {
		names = append(names[:maxCommandNames], "...")
	}
	return strings.Join(names, ", ")
}

func Target(eventType enums.Type, input map[string]interface{}, workingDirectory string) string {
	switch eventType {
	case enums.FileReadType, enums.FileWriteType:
		return Path(firstText(input, "file_path", "notebook_path"), workingDirectory)
	case enums.DirectoryReadType, enums.DirectoryWriteType:
		if path := Path(firstText(input, "path"), workingDirectory); path != "" {
			return path
		}
		return Path(workingDirectory, "")
	case enums.CLICallType:
		return CommandName(firstText(input, "command"))
	case enums.WebCallType:
		return Host(firstText(input, "url"))
	case enums.SubagentCallType:
		return firstText(input, "subagent_type")
	case enums.SkillCallType:
		return firstText(input, "skill")
	}
	return ""
}

func InputHash(eventType enums.Type, input map[string]interface{}, workingDirectory string) (string, error) {
	if command := firstText(input, "command"); eventType == enums.CLICallType && command != "" {
		input = map[string]interface{}{"command": command, "working_directory": Path(workingDirectory, "")}
	}
	return hashOf(input)
}

func OutputHash(output interface{}) (string, error) {
	if output == nil {
		return "", nil
	}
	return hashOf(output)
}

func StartedAgentID(eventType enums.Type, output interface{}) string {
	result, ok := output.(map[string]interface{})
	if !ok || eventType != enums.SubagentCallType {
		return ""
	}
	return firstText(result, "agentId")
}
