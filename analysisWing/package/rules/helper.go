package rules

import (
	"cmp"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/analysis"
)

type groupKey struct {
	projectID string
	subject   string
}

type group struct {
	evidence []analysis.Event
	wasted   []analysis.Event
}

func find(events []analysis.Event, rules ...Rule) []Finding {
	calls := analysis.SortedCalls(events)
	findings := []Finding{}
	for _, rule := range rules {
		findings = append(findings, rule.Find(calls)...)
	}
	modelOf := map[string]string{}
	for _, call := range calls {
		modelOf[call.EventID] = call.Model
	}
	for i := range findings {
		findings[i].Models = modelsBehind(findings[i], modelOf)
		if len(findings[i].Models) > 0 {
			findings[i].Message += " Done by " + strings.Join(findings[i].Models, " and ") + "."
		}
	}
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(strings.Compare(a.Rule, b.Rule), strings.Compare(a.ProjectID, b.ProjectID), strings.Compare(a.Subject, b.Subject))
	})
	return findings
}

func modelsBehind(finding Finding, modelOf map[string]string) []string {
	models := []string{}
	for _, eventID := range finding.WastedEventIDs {
		if model := modelOf[eventID]; model != "" && !slices.Contains(models, model) {
			models = append(models, model)
		}
	}
	slices.Sort(models)
	return models
}

func subjectOf(call analysis.Event) string {
	if call.Target == "" {
		return call.Tool
	}
	return call.Tool + " " + call.Target
}

func eventIDs(calls []analysis.Event) []string {
	ids := make([]string, 0, len(calls))
	for _, call := range analysis.SortedCalls(calls) {
		ids = append(ids, call.EventID)
	}
	return ids
}

func addRepeats(groups map[groupKey]*group, repeats []analysis.Event) {
	key := groupKey{projectID: repeats[0].ProjectID, subject: subjectOf(repeats[0])}
	if groups[key] == nil {
		groups[key] = &group{}
	}
	groups[key].evidence = append(groups[key].evidence, repeats...)
	groups[key].wasted = append(groups[key].wasted, repeats[1:]...)
}
