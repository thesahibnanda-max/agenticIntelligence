package exploration

import (
	"cmp"
	"slices"
	"strings"
)

const maxExamples = 20

func ComputeFunnel(params FunnelParams) FunnelResult {
	units := unitsOf(params.Calls, params.Scope)
	result := FunnelResult{
		Considered:       uint64(len(units)),
		Steps:            make([]FunnelStepResult, len(params.Steps)),
		FinishedExamples: []Example{},
		Models:           []FunnelGroup{},
	}
	for i := range result.Steps {
		result.Steps[i].StoppedExamples = []Example{}
	}
	waits := make([][]uint64, len(params.Steps))
	byModel := map[string][]uint64{}

	for _, unit := range units {
		reached := make([]Call, 0, len(params.Steps))
		for _, call := range unit {
			if len(reached) < len(params.Steps) && matches(call, params.Steps[len(reached)]) {
				reached = append(reached, call)
			}
		}
		if len(reached) == 0 {
			continue
		}
		model := byModel[reached[0].Model]
		if model == nil {
			model = make([]uint64, len(params.Steps))
			byModel[reached[0].Model] = model
		}
		for i, call := range reached {
			result.Steps[i].Reached++
			model[i]++
			if i > 0 {
				waits[i] = append(waits[i], uint64(call.StartedAtUs-reached[i-1].StartedAtUs)/1000)
			}
		}
		last := exampleOf(reached[len(reached)-1])
		if len(reached) == len(params.Steps) {
			if len(result.FinishedExamples) < maxExamples {
				result.FinishedExamples = append(result.FinishedExamples, last)
			}
			continue
		}
		step := &result.Steps[len(reached)-1]
		step.Stopped++
		if len(step.StoppedExamples) < maxExamples {
			step.StoppedExamples = append(step.StoppedExamples, last)
		}
	}

	for i, wait := range waits {
		slices.Sort(wait)
		result.Steps[i].MedianMsFromPrevious = percentile(wait, 50)
		result.Steps[i].P90MsFromPrevious = percentile(wait, 90)
	}
	for model, reached := range byModel {
		result.Models = append(result.Models, FunnelGroup{Model: model, Reached: reached})
	}
	slices.SortFunc(result.Models, func(a, b FunnelGroup) int {
		return cmp.Or(cmp.Compare(b.Reached[0], a.Reached[0]), strings.Compare(a.Model, b.Model))
	})
	return result
}
