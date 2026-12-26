package rules

import (
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

const minSameReads = 3

type repeatedReads struct{}

type readKey struct {
	agentID   string
	inputHash string
}

func (repeatedReads) Find(calls []analysis.Event) []Finding {
	groups := map[groupKey]*group{}
	reads := map[readKey][]analysis.Event{}
	for _, call := range calls {
		isKnown := call.IsSuccessful != nil && *call.IsSuccessful && call.InputHash != "" && call.OutputHash != ""
		if call.Type != enums.FileReadType || !isKnown {
			continue
		}
		key := readKey{agentID: call.AgentID, inputHash: call.InputHash}
		same := reads[key]
		if len(same) > 0 && same[0].OutputHash != call.OutputHash {
			if len(same) >= minSameReads {
				addRepeats(groups, same)
			}
			same = nil
		}
		reads[key] = append(same, call)
	}
	for _, same := range reads {
		if len(same) >= minSameReads {
			addRepeats(groups, same)
		}
	}

	findings := make([]Finding, 0, len(groups))
	for key, group := range groups {
		findings = append(findings, Finding{
			Rule:           "repeated_reads",
			ProjectID:      key.projectID,
			Subject:        key.subject,
			Message:        fmt.Sprintf("%d reads returned exactly what the agent had already read.", len(group.wasted)),
			Suggestion:     "Read it once and work from that, unless something has changed the file.",
			WastedMs:       analysis.ActiveMs(group.wasted),
			EventIDs:       eventIDs(group.evidence),
			WastedEventIDs: eventIDs(group.wasted),
		})
	}
	return findings
}
