package comparison

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

func Totals(tasks []Task) []ModelTotals {
	byModel := map[string][]Task{}
	for _, task := range tasks {
		byModel[task.Model] = append(byModel[task.Model], task)
	}
	totals := make([]ModelTotals, 0, len(byModel))
	for model, tasks := range byModel {
		total := ModelTotals{Model: model, Tasks: uint(len(tasks)), Groups: []GroupStats{}}
		for _, task := range tasks {
			total.Calls += task.Calls
			total.FailedCalls += task.FailedCalls
			total.RepeatedCalls += task.RepeatedCalls
			total.InputTokens += task.InputTokens
			total.OutputTokens += task.OutputTokens
			total.CacheReadTokens += task.CacheReadTokens
			total.CacheWriteTokens += task.CacheWriteTokens
		}
		byGroup := byGroup(tasks)
		for _, group := range sortedGroups(byGroup) {
			total.Groups = append(total.Groups, GroupStats{Group: group, Stats: statsOf(model, byGroup[group])})
		}
		totals = append(totals, total)
	}
	slices.SortFunc(totals, func(a, b ModelTotals) int {
		return cmp.Or(cmp.Compare(b.Tasks, a.Tasks), strings.Compare(a.Model, b.Model))
	})
	return totals
}

func Compare(tasks []Task, firstModel string, secondModel string) []Comparison {
	first, second := byGroup(tasksOf(tasks, firstModel)), byGroup(tasksOf(tasks, secondModel))
	all := maps.Clone(first)
	maps.Copy(all, second)

	comparisons := make([]Comparison, 0, len(all))
	for _, group := range sortedGroups(all) {
		if group.Kind == enums.AnsweringTask {
			continue
		}
		comparisons = append(comparisons, compareGroup(group, firstModel, first[group], secondModel, second[group]))
	}
	return comparisons
}

func EqualModels(tasks []Task) []Comparison {
	groups := byGroup(tasks)
	equal := []Comparison{}
	for _, group := range sortedGroups(groups) {
		models := map[string]struct{}{}
		for _, task := range groups[group] {
			models[task.Model] = struct{}{}
		}
		names := slices.Sorted(maps.Keys(models))
		for i, firstModel := range names {
			for _, secondModel := range names[i+1:] {
				for _, comparison := range Compare(groups[group], firstModel, secondModel) {
					if comparison.Result == enums.EqualResult {
						equal = append(equal, comparison)
					}
				}
			}
		}
	}
	return equal
}
