package rules

import (
	"fmt"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

const minFailedSessions = 3

type recurringFailures struct{}

type sessionResult struct {
	failures  []analysis.Event
	hasWorked bool
}

func (r recurringFailures) Find(calls []analysis.Event) []Finding {
	sessions := map[string]map[string]struct{}{}
	results := map[groupKey]map[string]*sessionResult{}
	for _, call := range calls {
		if sessions[call.ProjectID] == nil {
			sessions[call.ProjectID] = map[string]struct{}{}
		}
		sessions[call.ProjectID][call.SessionID] = struct{}{}
		if call.IsSuccessful == nil || !r.isComparable(call) {
			continue
		}

		key := groupKey{projectID: call.ProjectID, subject: subjectOf(call)}
		if results[key] == nil {
			results[key] = map[string]*sessionResult{}
		}
		if results[key][call.SessionID] == nil {
			results[key][call.SessionID] = &sessionResult{}
		}
		if call.HasFailed() {
			results[key][call.SessionID].failures = append(results[key][call.SessionID].failures, call)
		} else {
			results[key][call.SessionID].hasWorked = true
		}
	}

	findings := []Finding{}
	for key, bySession := range results {
		failedSessions, wastedMs := 0, uint64(0)
		var failures []analysis.Event
		for _, result := range bySession {
			if result.hasWorked {
				continue
			}
			failedSessions++
			wastedMs += analysis.ActiveMs(result.failures)
			failures = append(failures, result.failures...)
		}
		if failedSessions < minFailedSessions {
			continue
		}
		findings = append(findings, Finding{
			Rule:           "recurring_failures",
			ProjectID:      key.projectID,
			Subject:        key.subject,
			Message:        fmt.Sprintf("It failed in %d of the last %d sessions and never worked in those %d.", failedSessions, len(sessions[key.projectID]), failedSessions),
			Suggestion:     "Note the right way to do this in the instructions file of the agent, so the agent stops guessing.",
			WastedMs:       wastedMs,
			EventIDs:       eventIDs(failures),
			WastedEventIDs: eventIDs(failures),
		})
	}
	return findings
}

func (recurringFailures) isComparable(call analysis.Event) bool {
	return call.Type != enums.CLICallType || (call.Target != "" && !strings.HasSuffix(call.Target, "..."))
}
