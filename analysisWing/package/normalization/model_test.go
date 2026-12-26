package normalization

import (
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

func TestModelName(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"claude-opus-4-6":                            "claude-opus-4-6",
		" Claude-Opus-4-6[1m] ":                      "claude-opus-4-6",
		"claude-opus-4-6-20260101":                   "claude-opus-4-6",
		"claude-opus-4-6-20260101[1m]":               "claude-opus-4-6",
		"claude-opus-4-6@20260101":                   "claude-opus-4-6",
		"us.anthropic.claude-opus-4-6-20260101-v1:0": "claude-opus-4-6",
		"anthropic.claude-opus-4-6-v1":               "claude-opus-4-6",
		"anthropic/claude-opus-4-6":                  "claude-opus-4-6",
		"arn:aws:bedrock:us-east-1:1:inference-profile/us.anthropic.claude-haiku-5-5-20260901-v1:0": "claude-haiku-5-5",
		"claude-3-5-sonnet-latest": "claude-3-5-sonnet",
		"claude-sonnet-5":          "claude-sonnet-5",
		"my-own-model":             "my-own-model",
		"<synthetic>":              "",
		"":                         "",
		"  ":                       "",
	} {
		if got := ModelName(name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
		if got := ModelName(want); got != want {
			t.Errorf("%q changes again to %q", want, got)
		}
	}
}

func TestOnlyReads(t *testing.T) {
	t.Parallel()
	for command, want := range map[string]bool{
		"cat a.go":                         true,
		"cd app && grep -rn x . | head -5": true,
		"sed -n 1,40p a.go; echo; ls -la":  true,
		"git log --oneline | cat":          true,
		"git status":                       true,
		"cat a 2>/dev/null":                true,
		"cat a 2>&1 | wc -l":               true,
		"for f in *.go; do wc -l $f; done": true,
		"if [ -f x ]; then cat x; fi":      true,
		"find . -name '*.go'":              true,
		"sed -i s/a/b/ a.go":               false,
		"sed -i.bak s/a/b/ a.go":           false,
		"find . -name x -delete":           false,
		"find . -exec rm {} ;":             false,
		"cat a > b":                        false,
		"cat <<'E' > b\nx\nE":              false,
		"cat a >> b":                       false,
		"cat a | tee b":                    false,
		"sort -o a a":                      false,
		"git commit -m x":                  false,
		"git":                              false,
		"cat a; rm b":                      false,
		"cat $(rm b)":                      false,
		"npm test":                         false,
		"cd app":                           false,
		"echo hi":                          false,
		"echo hi > a":                      false,
		"$TOOL a":                          false,
		"cat 'unclosed":                    false,
		"":                                 false,
	} {
		if got := OnlyReads(enums.CLICallType, map[string]interface{}{"command": command}); got != want {
			t.Errorf("%q: got %t", command, got)
		}
	}
	for eventType, want := range map[enums.Type]bool{enums.FileReadType: true, enums.DirectoryReadType: true, enums.FileWriteType: false, enums.WebCallType: false, enums.MCPCallType: false} {
		if got := OnlyReads(eventType, nil); got != want {
			t.Errorf("%s: got %t", eventType, got)
		}
	}
}
