package exploration

import (
	"cmp"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

const (
	OtherCalls      = "other calls"
	EndOfTask       = "end of task"
	maxNodesPerStep = 8
	maxFlowExamples = 10
)

type flowLinkKey struct {
	step     int
	from, to string
}

func ComputeFlow(params FlowParams) FlowResult {
	type path struct {
		names []string
		calls []Call
	}
	paths := make([]path, 0)
	for _, unit := range unitsOf(params.Calls, enums.TaskScope) {
		current := path{}
		for _, call := range unit {
			name := nameOf(call)
			if len(current.names) == 0 && params.StartCall != "" && name != params.StartCall {
				continue
			}
			if !params.KeepRepeats && len(current.names) > 0 && current.names[len(current.names)-1] == name {
				continue
			}
			if len(current.names) == params.Depth {
				break
			}
			current.names = append(current.names, name)
			current.calls = append(current.calls, call)
		}
		if len(current.names) > 0 {
			paths = append(paths, current)
		}
	}

	shown := make([]map[string]bool, params.Depth)
	for step := range shown {
		counts := map[string]int{}
		for _, path := range paths {
			if step < len(path.names) {
				counts[path.names[step]]++
			}
		}
		names := make([]string, 0, len(counts))
		for name := range counts {
			names = append(names, name)
		}
		slices.SortFunc(names, func(a, b string) int {
			return cmp.Or(cmp.Compare(counts[b], counts[a]), strings.Compare(a, b))
		})
		shown[step] = map[string]bool{}
		for _, name := range names[:min(len(names), maxNodesPerStep)] {
			shown[step][name] = true
		}
	}

	nodes, links := map[flowLinkKey]*FlowNode{}, map[flowLinkKey]*FlowLink{}
	addNode := func(step int, name string) {
		key := flowLinkKey{step: step, from: name}
		if nodes[key] == nil {
			nodes[key] = &FlowNode{Step: step, Name: name}
		}
		nodes[key].Tasks++
	}
	for _, path := range paths {
		previous := ""
		for step := range params.Depth {
			name := EndOfTask
			if step < len(path.names) {
				if name = path.names[step]; !shown[step][name] {
					name = OtherCalls
				}
			}
			addNode(step, name)
			if step > 0 {
				key := flowLinkKey{step: step, from: previous, to: name}
				link := links[key]
				if link == nil {
					link = &FlowLink{Step: step, From: previous, To: name, Examples: []Example{}}
					links[key] = link
				}
				link.Tasks++
				if len(link.Examples) < maxFlowExamples {
					link.Examples = append(link.Examples, exampleOf(path.calls[min(step, len(path.calls)-1)]))
				}
			}
			if name == EndOfTask {
				break
			}
			previous = name
		}
	}

	result := FlowResult{Tasks: uint64(len(paths)), Nodes: make([]FlowNode, 0, len(nodes)), Links: make([]FlowLink, 0, len(links))}
	for _, node := range nodes {
		result.Nodes = append(result.Nodes, *node)
	}
	for _, link := range links {
		result.Links = append(result.Links, *link)
	}
	slices.SortFunc(result.Nodes, func(a, b FlowNode) int {
		return cmp.Or(cmp.Compare(a.Step, b.Step), cmp.Compare(b.Tasks, a.Tasks), strings.Compare(a.Name, b.Name))
	})
	slices.SortFunc(result.Links, func(a, b FlowLink) int {
		return cmp.Or(cmp.Compare(a.Step, b.Step), cmp.Compare(b.Tasks, a.Tasks), strings.Compare(a.From, b.From), strings.Compare(a.To, b.To))
	})
	return result
}
