package rules

import (
	"fmt"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/comparison"
)

func FindEqualModels(tasks []comparison.Task) []Finding {
	findings := []Finding{}
	for _, equal := range comparison.EqualModels(tasks) {
		first, second := equal.First, equal.Second
		work := strings.ToLower(string(equal.Kind)) + " tasks"
		if equal.Effort != "" {
			work += " at " + equal.Effort + " effort"
		}
		if equal.IsSubagent {
			work += " by subagents"
		}
		findings = append(findings, Finding{
			Rule:           "equal_model",
			ProjectID:      equal.ProjectID,
			Subject:        fmt.Sprintf("%s and %s for %s", first.Model, second.Model, work),
			Message:        fmt.Sprintf("Both did equally well in %d and %d tasks. Half of the tasks used more than %d and %d output tokens.", first.Tasks, second.Tasks, first.MedianOutputTokens, second.MedianOutputTokens),
			Suggestion:     "Either model works for this. Compare their token prices to choose one.",
			EventIDs:       []string{},
			WastedEventIDs: []string{},
			Models:         []string{first.Model, second.Model},
		})
	}
	return findings
}
