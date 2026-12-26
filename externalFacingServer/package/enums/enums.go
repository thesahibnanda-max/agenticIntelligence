package enums

type Agent string

const (
	ClaudeCode Agent = "CLAUDE_CODE"
)

func (a Agent) IsValid() bool {
	switch a {
	case ClaudeCode:
		return true
	}
	return false
}
