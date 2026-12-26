package rules

import (
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"
)

const (
	maxUnhelpfulPercentage = 25
	minUnhelpfulCalls      = 3
	minUnhelpfulMs         = 60_000
)

type unhelpfulCalls struct{}

func (unhelpfulCalls) Find(calls []analysis.Event) []Finding {
	scored := map[groupKey]int{}
	unhelpful := map[groupKey][]analysis.Event{}
	for _, call := range calls {
		if call.UsefulnessPercentage == nil {
			continue
		}
		key := groupKey{projectID: call.ProjectID, subject: call.Tool}
		scored[key]++
		if *call.UsefulnessPercentage <= maxUnhelpfulPercentage {
			unhelpful[key] = append(unhelpful[key], call)
		}
	}

	findings := make([]Finding, 0, len(unhelpful))
	for key, wasted := range unhelpful {
		wastedMs := analysis.ActiveMs(wasted)
		if len(wasted) < minUnhelpfulCalls && wastedMs < minUnhelpfulMs {
			continue
		}
		findings = append(findings, Finding{
			Rule:           "unhelpful_calls",
			ProjectID:      key.projectID,
			Subject:        key.subject,
			Message:        fmt.Sprintf("%d of %d scored %s calls helped little or not at all.", len(wasted), scored[key], key.subject),
			Suggestion:     "Check what these calls were looking for, and note in the instructions file of the agent where to find it.",
			WastedMs:       wastedMs,
			EventIDs:       eventIDs(wasted),
			WastedEventIDs: eventIDs(wasted),
		})
	}
	return findings
}
