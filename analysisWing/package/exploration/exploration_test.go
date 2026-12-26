package exploration

import (
	"reflect"
	"slices"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

type calls struct {
	list []Call
}

func (c *calls) add(turn string, names ...string) *calls {
	for _, name := range names {
		call := Call{EventID: string(rune('a' + len(c.list))), SessionID: "s", TurnID: turn, Tool: name, Type: "TOOL_CALL", Model: "m", StartedAtUs: int64(len(c.list)) * 1_000_000}
		if last := name[len(name)-1]; last == '!' || last == '+' {
			call.Tool, call.IsSuccessful = name[:len(name)-1], new(last == '+')
		}
		c.list = append(c.list, call)
	}
	return c
}

func TestFunnel(t *testing.T) {
	t.Parallel()
	c := (&calls{}).
		add("1", "read", "edit", "test!", "edit", "test+").
		add("2", "edit", "read", "test+").
		add("3", "read", "x", "edit").
		add("4", "read").
		add("5", "x")
	slices.Reverse(c.list)
	steps := []FunnelStep{{Tool: "read"}, {Tool: "edit"}, {Tool: "test", Result: enums.SucceededResult}}
	result := ComputeFunnel(FunnelParams{Calls: c.list, Steps: steps, Scope: enums.TaskScope})
	got := [][2]uint64{}
	for _, step := range result.Steps {
		got = append(got, [2]uint64{step.Reached, step.Stopped})
	}
	if want := [][2]uint64{{4, 2}, {2, 1}, {1, 0}}; !reflect.DeepEqual(got, want) || result.Considered != 5 {
		t.Errorf("got %v of %d, want %v", got, result.Considered, want)
	}
	if median := result.Steps[1].MedianMsFromPrevious; median == nil || *median != 1000 || *result.Steps[1].P90MsFromPrevious != 2000 || *result.Steps[2].MedianMsFromPrevious != 3000 || result.Steps[0].MedianMsFromPrevious != nil {
		t.Errorf("got %+v", result.Steps)
	}
	if len(result.FinishedExamples) != 1 || result.FinishedExamples[0].TurnID != "1" || len(result.Steps[0].StoppedExamples) != 2 || result.Steps[0].StoppedExamples[0].TurnID != "4" {
		t.Errorf("got %+v and %+v", result.FinishedExamples, result.Steps[0].StoppedExamples)
	}
	if want := []FunnelGroup{{Model: "m", Reached: []uint64{4, 2, 1}}}; !reflect.DeepEqual(result.Models, want) {
		t.Errorf("got %+v", result.Models)
	}
	if session := ComputeFunnel(FunnelParams{Calls: c.list, Steps: steps, Scope: enums.SessionScope}); session.Considered != 1 || session.Steps[2].Reached != 1 {
		t.Errorf("got %+v", session)
	}
}

func TestOneCallIsNeverTwoSteps(t *testing.T) {
	t.Parallel()
	c := (&calls{}).add("1", "read").add("2", "read", "read")
	result := ComputeFunnel(FunnelParams{Calls: c.list, Steps: []FunnelStep{{Tool: "read"}, {Tool: "read"}}, Scope: enums.TaskScope})
	if result.Steps[0].Reached != 2 || result.Steps[1].Reached != 1 {
		t.Errorf("got %+v", result.Steps)
	}
}

func TestFlow(t *testing.T) {
	t.Parallel()
	c := (&calls{}).add("1", "read", "read", "edit", "test").add("2", "read", "edit").add("3", "x", "read")
	result := ComputeFlow(FlowParams{Calls: c.list, Depth: 3})
	if want := []FlowNode{{0, "read", 2}, {0, "x", 1}, {1, "edit", 2}, {1, "read", 1}, {2, EndOfTask, 2}, {2, "test", 1}}; !reflect.DeepEqual(result.Nodes, want) || result.Tasks != 3 {
		t.Errorf("got %+v", result.Nodes)
	}
	if first := result.Links[0]; first.From != "read" || first.To != "edit" || first.Tasks != 2 || len(first.Examples) != 2 {
		t.Errorf("got %+v", first)
	}
	repeated := ComputeFlow(FlowParams{Calls: c.list, Depth: 3, KeepRepeats: true, StartCall: "read"})
	if want := []FlowNode{{0, "read", 3}, {1, "edit", 1}, {1, EndOfTask, 1}, {1, "read", 1}, {2, "edit", 1}, {2, EndOfTask, 1}}; !reflect.DeepEqual(repeated.Nodes, want) {
		t.Errorf("got %+v", repeated.Nodes)
	}
	many := &calls{}
	for i := range 30 {
		many.add(string(rune('A'+i)), string(rune('A'+i%12)), "z")
	}
	nodes := ComputeFlow(FlowParams{Calls: many.list, Depth: 2}).Nodes
	var tasks uint64
	names := 0
	for _, node := range nodes {
		if node.Step == 0 {
			tasks += node.Tasks
			names++
		}
	}
	if tasks != 30 || names != maxNodesPerStep+1 {
		t.Errorf("got %d tasks in %d nodes", tasks, names)
	}
}
