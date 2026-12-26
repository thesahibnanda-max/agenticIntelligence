package app

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/preRequisites/package/requirement"
)

type fakeRequirement struct {
	name string
	err  error
}

func (f fakeRequirement) Name() string { return f.name }

func (f fakeRequirement) Check(context.Context) (string, error) { return "fine", f.err }

func TestOneAgentIsEnough(t *testing.T) {
	t.Parallel()
	output := &bytes.Buffer{}
	missing, fine, old := fakeRequirement{name: "first", err: errors.New("missing")}, fakeRequirement{name: "second"}, fakeRequirement{name: "third", err: errors.New("too old")}
	a := &app{output: output, agents: []requirement.Requirement{missing, fine, old}}
	if err := a.Run(t.Context()); err != nil || output.String() != "second: fine\nNot used, first: missing\nNot used, third: too old\n" {
		t.Errorf("got %v and %q", err, output)
	}
	a.agents = []requirement.Requirement{missing, old}
	if err := a.Run(t.Context()); err == nil || !strings.Contains(err.Error(), "first: missing") || !strings.Contains(err.Error(), "third: too old") {
		t.Errorf("got %v", err)
	}
}
