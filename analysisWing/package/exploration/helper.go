package exploration

import (
	"cmp"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

type unitKey struct {
	sessionID string
	turnID    string
	agentID   string
}

func unitsOf(calls []Call, scope enums.FunnelScope) [][]Call {
	byKey := map[unitKey][]Call{}
	for _, call := range calls {
		key := unitKey{sessionID: call.SessionID}
		if scope == enums.TaskScope {
			key.turnID, key.agentID = call.TurnID, call.AgentID
		}
		byKey[key] = append(byKey[key], call)
	}
	units := make([][]Call, 0, len(byKey))
	for _, unit := range byKey {
		slices.SortFunc(unit, func(a, b Call) int {
			return cmp.Or(cmp.Compare(a.StartedAtUs, b.StartedAtUs), strings.Compare(a.EventID, b.EventID))
		})
		units = append(units, unit)
	}
	slices.SortFunc(units, func(a, b []Call) int {
		return cmp.Or(cmp.Compare(b[0].StartedAtUs, a[0].StartedAtUs), strings.Compare(b[0].EventID, a[0].EventID))
	})
	return units
}

func matches(call Call, step FunnelStep) bool {
	if (step.Tool != "" && call.Tool != step.Tool) || (step.Target != "" && call.Target != step.Target) || (step.Type != "" && call.Type != step.Type) {
		return false
	}
	switch step.Result {
	case enums.SucceededResult:
		return call.IsSuccessful != nil && *call.IsSuccessful
	case enums.FailedResult:
		return call.IsSuccessful != nil && !*call.IsSuccessful
	case enums.UnknownResult:
		return call.IsSuccessful == nil
	}
	return true
}

func exampleOf(call Call) Example {
	return Example{SessionID: call.SessionID, TurnID: call.TurnID, AgentID: call.AgentID, ProjectID: call.ProjectID, EventID: call.EventID, StartedAtUs: call.StartedAtUs}
}

func percentile(sorted []uint64, share uint64) *uint64 {
	if len(sorted) == 0 {
		return nil
	}
	return new(sorted[(uint64(len(sorted))*share+99)/100-1])
}

func nameOf(call Call) string {
	switch enums.Type(call.Type) {
	case enums.CLICallType, enums.SubagentCallType, enums.SkillCallType:
		if call.Target != "" {
			return call.Tool + " " + call.Target
		}
	}
	return call.Tool
}
