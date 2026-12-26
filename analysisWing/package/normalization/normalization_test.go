package normalization

import (
	"strings"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

func TestCommandName(t *testing.T) {
	t.Parallel()
	for command, want := range map[string]string{
		"":                        "",
		"npm test":                "npm test",
		"npm run build -- --prod": "npm run build",
		"npm --prefix web test":   "npm",
		"go vet ./... && go test ./... 2>&1 | tail -20":      "go vet, go test",
		"cd /src/app && npm test":                            "npm test",
		"set -e\ncd app\nmake build":                         "make build",
		"cd app":                                             "cd",
		"echo done":                                          "echo",
		"echo '{}' | jq .":                                   "jq",
		"cat a.txt | grep x | wc -l":                         "cat",
		"go test ./a; go test ./b":                           "go test",
		"./node_modules/.bin/jest --watch":                   "jest",
		"/opt/homebrew/bin/python3 -m pytest -k login":       "python3 -m pytest",
		"python3 script.py":                                  "python3",
		"kill $(lsof -ti:3000)":                              "kill",
		"for f in *.go; do gofmt -l $f; done":                "gofmt",
		"if [ -f x ]; then cargo test; else cargo build; fi": "cargo test, cargo build",
		"(cd web && yarn run lint) & wait":                   "yarn run lint",
		"timeout 30s go test ./...":                          "go test",
		"env CI=1 npm test":                                  "npm test",
		"sudo -u admin ls":                                   "sudo",
		"build() { make all; }\nls":                          "ls",
		"$TOOL run":                                          "",
		"echo ${(j:,:)list}; ls":                             "ls",
		"npm test 'unclosed":                                 "",
		"ls; cat a; sed b; awk c; find d; head e; tail f":    "ls, cat, sed, awk, find, ...",
	} {
		if got := CommandName(command); got != want {
			t.Errorf("%q: got %q, want %q", command, got, want)
		}
	}
}

func TestCommandNameHidesSecrets(t *testing.T) {
	t.Parallel()
	const secret = "hunter2"
	for _, command := range []string{
		"TOKEN=hunter2 npm test",
		"export TOKEN=hunter2 && npm test",
		"TOKEN=hunter2",
		"env TOKEN=hunter2 npm test",
		"curl -H 'Authorization: Bearer hunter2' https://user:hunter2@example.com/hunter2",
		"mysql -phunter2 app",
		"sshpass -p hunter2 ssh host",
		"sudo -S hunter2",
		"echo hunter2 | docker login -u me --password-stdin",
		"docker login hunter2",
		"cat <<EOF > .env\nhunter2\nEOF",
		"psql <<< hunter2",
		"vault hunter2",
		"npm config set //registry:_authToken hunter2",
		"\"hunter2\" run",
		"hunter2='a' ; ls",
	} {
		if got := CommandName(command); strings.Contains(got, secret) {
			t.Errorf("%q: got %q", command, got)
		}
	}
}

func TestTarget(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		eventType enums.Type
		input     map[string]interface{}
		want      string
	}{
		{enums.FileReadType, map[string]interface{}{"file_path": "/src/a/../b.go"}, "/src/b.go"},
		{enums.FileReadType, map[string]interface{}{"file_path": "b.go"}, "/work/b.go"},
		{enums.FileWriteType, map[string]interface{}{"notebook_path": "/src/n.ipynb"}, "/src/n.ipynb"},
		{enums.FileReadType, map[string]interface{}{"file_path": 5}, ""},
		{enums.DirectoryReadType, map[string]interface{}{"pattern": "secret"}, "/work"},
		{enums.DirectoryReadType, map[string]interface{}{"path": "src"}, "/work/src"},
		{enums.CLICallType, map[string]interface{}{"command": "cd x && go vet"}, "go vet"},
		{enums.WebCallType, map[string]interface{}{"url": "https://me:pass@Example.com:8080/a?token=x"}, "example.com"},
		{enums.WebCallType, map[string]interface{}{"query": "private question"}, ""},
		{enums.WebCallType, map[string]interface{}{"url": "http://[bad"}, ""},
		{enums.SubagentCallType, map[string]interface{}{"subagent_type": "Explore", "prompt": "x"}, "Explore"},
		{enums.SkillCallType, map[string]interface{}{"skill": "docs"}, "docs"},
		{enums.MCPCallType, map[string]interface{}{"path": "/x"}, ""},
		{"NEW_TYPE", nil, ""},
	} {
		if got := Target(test.eventType, test.input, "/work"); got != test.want {
			t.Errorf("%s %v: got %q, want %q", test.eventType, test.input, got, test.want)
		}
	}
	if got := Target(enums.DirectoryReadType, nil, ""); got != "" {
		t.Errorf("got %q without a working directory", got)
	}
}

func TestInputHash(t *testing.T) {
	t.Parallel()
	hash := func(eventType enums.Type, input map[string]interface{}, workingDirectory string) string {
		result, err := InputHash(eventType, input, workingDirectory)
		if err != nil || len(result) != 64 {
			t.Fatalf("got %q %v", result, err)
		}
		return result
	}
	read := func(offset float64) map[string]interface{} {
		return map[string]interface{}{"file_path": "/a", "offset": offset, "limit": 10.0, "x": 1.0, "y": 2.0, "z": 3.0}
	}
	for range 50 {
		if hash(enums.FileReadType, read(1), "/a") != hash(enums.FileReadType, read(1), "/b") {
			t.Fatal("the same read gave different hashes")
		}
	}
	if hash(enums.FileReadType, read(1), "/a") == hash(enums.FileReadType, read(2), "/a") {
		t.Fatal("different reads gave the same hash")
	}

	first := map[string]interface{}{"command": "npm test", "description": "Run tests"}
	second := map[string]interface{}{"command": "npm test ", "description": "Run them again", "timeout": 5.0}
	if hash(enums.CLICallType, first, "/a") != hash(enums.CLICallType, second, "/a/") {
		t.Fatal("the same command gave different hashes")
	}
	if hash(enums.CLICallType, first, "/a") == hash(enums.CLICallType, first, "/b") {
		t.Fatal("the same command in another directory gave the same hash")
	}
	if hash(enums.MCPCallType, first, "/a") == hash(enums.MCPCallType, second, "/a") {
		t.Fatal("different MCP calls gave the same hash")
	}
	hash(enums.UnknownType, nil, "")
}

func TestStartedAgentID(t *testing.T) {
	t.Parallel()
	result := map[string]interface{}{"agentId": " a1 "}
	if got := StartedAgentID(enums.SubagentCallType, result); got != "a1" {
		t.Errorf("got %q", got)
	}
	for _, output := range []interface{}{nil, "text", []interface{}{result}, map[string]interface{}{"agentId": 5}} {
		if got := StartedAgentID(enums.SubagentCallType, output); got != "" {
			t.Errorf("%v: got %q", output, got)
		}
	}
	if got := StartedAgentID(enums.MCPCallType, result); got != "" {
		t.Errorf("got %q for another type", got)
	}
}

func TestOutputHash(t *testing.T) {
	t.Parallel()
	hashes := map[string]bool{}
	for _, output := range []interface{}{"text", "", []interface{}{"text"}, map[string]interface{}{"a": 1.0, "b": 2.0, "c": 3.0}, false} {
		first, err := OutputHash(output)
		if err != nil || len(first) != 64 || hashes[first] {
			t.Fatalf("%v: got %q %v", output, first, err)
		}
		hashes[first] = true
		for range 20 {
			if again, _ := OutputHash(output); again != first {
				t.Fatalf("%v: got different hashes", output)
			}
		}
	}
	if hash, err := OutputHash(nil); err != nil || hash != "" {
		t.Fatalf("got %q %v", hash, err)
	}
}
