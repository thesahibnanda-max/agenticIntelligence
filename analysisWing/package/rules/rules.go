package rules

import "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"

const ProjectSessions = 10

type Rule interface {
	Find(calls []analysis.Event) []Finding
}

func FindInSession(events []analysis.Event) []Finding {
	return find(events, repeatedReads{}, unhelpfulCalls{}, retryLoops{})
}

func CountRepeatedCalls(events []analysis.Event) uint {
	repeated := map[string]struct{}{}
	for _, finding := range find(events, repeatedReads{}, retryLoops{}) {
		for _, eventID := range finding.WastedEventIDs {
			repeated[eventID] = struct{}{}
		}
	}
	return uint(len(repeated))
}

func FindInProject(events []analysis.Event) []Finding {
	return find(events, recurringFailures{})
}
