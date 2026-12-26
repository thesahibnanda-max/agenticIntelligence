package comparison

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

const (
	minBetterShare   = 0.6
	maxEqualShareGap = 0.15
	betterConfidence = 2.5
	equalConfidence  = 1.7
	evenShare        = 0.5
)

func byGroup(tasks []Task) map[Group][]Task {
	groups := map[Group][]Task{}
	for _, task := range tasks {
		group := Group{ProjectID: task.ProjectID, Kind: task.Kind, Effort: task.Effort, IsSubagent: task.IsSubagent}
		groups[group] = append(groups[group], task)
	}
	return groups
}

func sortedGroups(groups map[Group][]Task) []Group {
	return slices.SortedFunc(maps.Keys(groups), func(a, b Group) int {
		isSubagent := map[bool]int{true: 1}
		return cmp.Or(strings.Compare(a.ProjectID, b.ProjectID), strings.Compare(string(a.Kind), string(b.Kind)), strings.Compare(a.Effort, b.Effort), cmp.Compare(isSubagent[a.IsSubagent], isSubagent[b.IsSubagent]))
	})
}

func tasksOf(tasks []Task, model string) []Task {
	found := []Task{}
	for _, task := range tasks {
		if task.Model == model {
			found = append(found, task)
		}
	}
	return found
}

func statsOf(model string, tasks []Task) Stats {
	stats := Stats{Model: model, Tasks: uint(len(tasks))}
	scored, usefulness := uint(0), uint(0)
	for _, task := range tasks {
		stats.Calls += task.Calls
		stats.FailedCalls += task.FailedCalls
		stats.RepeatedCalls += task.RepeatedCalls
		scored += task.ScoredCalls
		usefulness += task.TotalUsefulness
	}
	if scored > 0 {
		average := float64(usefulness) / float64(scored)
		stats.AverageUsefulness = &average
	}
	stats.MedianTimeMs = medianOf(tasks, func(task Task) uint64 { return task.TimeMs })
	stats.MedianInputTokens = medianOf(tasks, func(task Task) uint64 { return task.InputTokens })
	stats.MedianOutputTokens = medianOf(tasks, func(task Task) uint64 { return task.OutputTokens })
	stats.MedianCacheReadTokens = medianOf(tasks, func(task Task) uint64 { return task.CacheReadTokens })
	stats.MedianCacheWriteTokens = medianOf(tasks, func(task Task) uint64 { return task.CacheWriteTokens })
	return stats
}

func medianOf(tasks []Task, valueOf func(task Task) uint64) uint64 {
	if len(tasks) == 0 {
		return 0
	}
	values := make([]uint64, 0, len(tasks))
	for _, task := range tasks {
		values = append(values, valueOf(task))
	}
	slices.Sort(values)
	low, high := values[(len(values)-1)/2], values[len(values)/2]
	return low + (high-low+1)/2
}

func compareGroup(group Group, firstModel string, first []Task, secondModel string, second []Task) Comparison {
	comparison := Comparison{Group: group, First: statsOf(firstModel, first), Second: statsOf(secondModel, second), Measures: []Measure{}}
	if len(first) < MinTasks || len(second) < MinTasks {
		comparison.Result = enums.NotEnoughDataResult
		return comparison
	}

	winners, isEqual := map[string]struct{}{}, true
	for _, measure := range []struct {
		name    string
		valueOf func(task Task) float64
	}{
		{FailedCallsMeasure, func(task Task) float64 { return shareOf(task.FailedCalls, task.Calls) }},
		{RepeatedCallsMeasure, func(task Task) float64 { return shareOf(task.RepeatedCalls, task.Calls) }},
		{TimeMeasure, func(task Task) float64 { return float64(task.TimeMs) }},
	} {
		compared := Measure{Name: measure.name, Result: enums.NoClearDifferenceResult}
		lower, uncertainty := lowerShare(valuesOf(first, measure.valueOf), valuesOf(second, measure.valueOf))
		switch {
		case lower >= minBetterShare && lower-betterConfidence*uncertainty > evenShare:
			compared.Result, compared.BetterModel = enums.BetterResult, firstModel
		case lower <= 1-minBetterShare && lower+betterConfidence*uncertainty < evenShare:
			compared.Result, compared.BetterModel = enums.BetterResult, secondModel
		case math.Abs(lower-evenShare)+equalConfidence*uncertainty < maxEqualShareGap:
			compared.Result = enums.EqualResult
		}
		if compared.BetterModel != "" {
			winners[compared.BetterModel] = struct{}{}
		}
		isEqual = isEqual && compared.Result == enums.EqualResult
		comparison.Measures = append(comparison.Measures, compared)
	}

	switch {
	case len(winners) > 1:
		comparison.Result = enums.MixedResult
	case len(winners) == 1:
		comparison.Result = enums.BetterResult
		comparison.BetterModel = slices.Collect(maps.Keys(winners))[0]
	case isEqual:
		comparison.Result = enums.EqualResult
	default:
		comparison.Result = enums.NoClearDifferenceResult
	}
	return comparison
}

func shareOf(part uint, whole uint) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole)
}

func valuesOf(tasks []Task, valueOf func(task Task) float64) []float64 {
	values := make([]float64, 0, len(tasks))
	for _, task := range tasks {
		values = append(values, valueOf(task))
	}
	slices.Sort(values)
	return values
}

func lowerShare(first []float64, second []float64) (share float64, uncertainty float64) {
	firstWins := winsAgainst(first, second)
	secondWins := winsAgainst(second, first)
	share = averageOf(firstWins)
	variance := varianceOf(firstWins)/float64(len(first)) + varianceOf(secondWins)/float64(len(second))
	return share, math.Sqrt(variance)
}

func winsAgainst(values []float64, others []float64) []float64 {
	wins := make([]float64, 0, len(values))
	for _, value := range values {
		notHigher, _ := slices.BinarySearch(others, value)
		higher, _ := slices.BinarySearch(others, math.Nextafter(value, math.Inf(1)))
		ties := higher - notHigher
		wins = append(wins, (float64(len(others)-higher)+float64(ties)/2)/float64(len(others)))
	}
	return wins
}

func averageOf(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func varianceOf(values []float64) float64 {
	average, total := averageOf(values), 0.0
	for _, value := range values {
		total += (value - average) * (value - average)
	}
	return total / float64(len(values)-1)
}
