package rules

import (
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

const minFailedAttempts = 3

type retryLoops struct{}

type attemptKey struct {
	agentID   string
	tool      string
	inputHash string
}

func (r retryLoops) Find(calls []analysis.Event) []Finding {
	groups := map[groupKey]*group{}
	attempts := map[attemptKey][]analysis.Event{}
	finish := func(key attemptKey) {
		if failures := attempts[key]; len(failures) >= minFailedAttempts {
			addRepeats(groups, failures)
		}
		delete(attempts, key)
	}

	for _, call := range calls {
		key := attemptKey{agentID: call.AgentID, tool: call.Tool, inputHash: call.InputHash}
		if !r.onlyReads(call) {
			for other := range attempts {
				if other != key {
					finish(other)
				}
			}
		}
		if call.HasFailed() && call.InputHash != "" {
			attempts[key] = append(attempts[key], call)
		} else {
			finish(key)
		}
	}
	for key := range attempts {
		finish(key)
	}

	findings := make([]Finding, 0, len(groups))
	for key, group := range groups {
		findings = append(findings, Finding{
			Rule:           "retry_loops",
			ProjectID:      key.projectID,
			Subject:        key.subject,
			Message:        fmt.Sprintf("The same failing call was repeated %d times with nothing changed in between.", len(group.wasted)),
			Suggestion:     "Read the error and change something before trying again.",
			WastedMs:       analysis.ActiveMs(group.wasted),
			EventIDs:       eventIDs(group.evidence),
			WastedEventIDs: eventIDs(group.wasted),
		})
	}
	return findings
}

func (retryLoops) onlyReads(call analysis.Event) bool {
	switch call.Type {
	case enums.FileReadType, enums.DirectoryReadType, enums.WebCallType:
		return true
	}
	return false
}
