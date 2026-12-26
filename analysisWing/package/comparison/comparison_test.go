package comparison

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
)

type habit struct {
	failures float64
	repeats  float64
	time     float64
}

func history(random *rand.Rand, model string, count int, h habit) []Task {
	tasks := []Task{}
	for range count {
		task := Task{ProjectID: "p", Model: model, Effort: "high", Kind: enums.BuildingTask, Calls: 5 + uint(random.IntN(20)), OutputTokens: 100, ScoredCalls: 1, TotalUsefulness: 90}
		for range task.Calls {
			if random.Float64() < h.failures {
				task.FailedCalls++
			}
			if random.Float64() < h.repeats {
				task.RepeatedCalls++
			}
		}
		task.TimeMs = uint64(h.time * 60_000 * (0.3 + random.ExpFloat64()))
		tasks = append(tasks, task)
	}
	return tasks
}

func compareOne(t *testing.T, first []Task, second []Task) Comparison {
	t.Helper()
	comparisons := Compare(slices.Concat(first, second), "a", "b")
	if len(comparisons) != 1 {
		t.Fatalf("got %+v", comparisons)
	}
	return comparisons[0]
}

func TestKnownAnswers(t *testing.T) {
	t.Parallel()
	normal := habit{failures: 0.1, repeats: 0.05, time: 1}
	for name, test := range map[string]struct {
		a, b      habit
		count     int
		want      enums.ComparisonResult
		better    string
		minRight  int
		neverSays enums.ComparisonResult
	}{
		"b fails far more":       {normal, habit{0.35, 0.05, 1}, 60, enums.BetterResult, "a", 97, enums.EqualResult},
		"a is much slower":       {habit{0.1, 0.05, 4}, normal, 60, enums.BetterResult, "b", 97, enums.EqualResult},
		"a fails less, b faster": {habit{0.02, 0.05, 4}, habit{0.4, 0.05, 1}, 60, enums.MixedResult, "", 97, enums.EqualResult},
		"same habits, few tasks": {normal, normal, 25, enums.NoClearDifferenceResult, "", 90, ""},
		"same habits, many":      {normal, normal, 400, enums.EqualResult, "", 95, enums.MixedResult},
		"too few tasks":          {normal, habit{0.9, 0.9, 9}, 19, enums.NotEnoughDataResult, "", 100, enums.BetterResult},
	} {
		right := 0
		for seed := range 100 {
			random := rand.New(rand.NewPCG(uint64(seed), 7))
			result := compareOne(t, history(random, "a", test.count, test.a), history(random, "b", test.count, test.b))
			if result.Result == test.want && result.BetterModel == test.better {
				right++
			}
			if result.Result == test.neverSays {
				t.Errorf("%s: seed %d wrongly says %s", name, seed, result.Result)
			}
		}
		if right < test.minRight {
			t.Errorf("%s: right only %d of 100 times", name, right)
		}
	}
}

func TestChanceIsNotMistakenForADifference(t *testing.T) {
	t.Parallel()
	wrong := 0
	for seed := range 1000 {
		random := rand.New(rand.NewPCG(uint64(seed), 11))
		same := habit{failures: 0.15, repeats: 0.05, time: 1}
		if result := compareOne(t, history(random, "a", 20+random.IntN(80), same), history(random, "b", 20+random.IntN(80), same)); result.BetterModel != "" || result.Result == enums.MixedResult {
			wrong++
		}
	}
	if wrong > 60 {
		t.Errorf("two equal models were called different %d of 1000 times", wrong)
	}
}

func TestOnlyFairGroupsAreCompared(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(1, 1))
	base := history(random, "a", 30, habit{0.1, 0, 1})
	other := func(change func(*Task)) []Task {
		tasks := history(random, "b", 30, habit{0.9, 0, 9})
		for i := range tasks {
			change(&tasks[i])
		}
		return tasks
	}
	for name, change := range map[string]func(*Task){
		"project":  func(task *Task) { task.ProjectID = "q" },
		"effort":   func(task *Task) { task.Effort = "low" },
		"kind":     func(task *Task) { task.Kind = enums.ExploringTask },
		"subagent": func(task *Task) { task.IsSubagent = true },
	} {
		comparisons := Compare(slices.Concat(base, other(change)), "a", "b")
		if len(comparisons) != 2 {
			t.Errorf("%s: got %d groups", name, len(comparisons))
		}
		for _, comparison := range comparisons {
			if comparison.Result != enums.NotEnoughDataResult || comparison.First.Tasks+comparison.Second.Tasks != 30 {
				t.Errorf("%s: got %+v", name, comparison)
			}
		}
	}
	if comparisons := Compare(other(func(task *Task) { task.Kind, task.Calls = enums.AnsweringTask, 0 }), "a", "b"); len(comparisons) != 0 {
		t.Errorf("answers without calls have nothing to compare, got %+v", comparisons)
	}
}

func TestScoresAndTokensNeverDecide(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(2, 2))
	first, second := history(random, "a", 60, habit{0.1, 0.05, 1}), history(random, "b", 60, habit{0.1, 0.05, 1})
	before := compareOne(t, first, second)
	for i := range second {
		second[i].TotalUsefulness, second[i].OutputTokens, second[i].InputTokens = 1, 1_000_000, 5
	}
	after := compareOne(t, first, second)
	if after.Result != before.Result || !reflect.DeepEqual(after.Measures, before.Measures) || after.Second.MedianOutputTokens != 1_000_000 || *after.Second.AverageUsefulness != 1 {
		t.Errorf("before %+v\nafter  %+v", before, after)
	}
}

func TestSwappingModelsSwapsTheAnswer(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(3, 3))
	tasks := slices.Concat(history(random, "a", 40, habit{0.05, 0, 1}), history(random, "b", 50, habit{0.4, 0, 1}))
	forward, backward := Compare(tasks, "a", "b")[0], Compare(tasks, "b", "a")[0]
	if forward.BetterModel != "a" || backward.BetterModel != "a" || !reflect.DeepEqual(forward.First, backward.Second) || !reflect.DeepEqual(forward.Measures, backward.Measures) {
		t.Errorf("got %+v\nand %+v", forward, backward)
	}
	random.Shuffle(len(tasks), func(i, j int) { tasks[i], tasks[j] = tasks[j], tasks[i] })
	if shuffled := Compare(tasks, "a", "b")[0]; !reflect.DeepEqual(shuffled, forward) {
		t.Errorf("the order of tasks changed the answer:\n%+v\n%+v", shuffled, forward)
	}
}

func TestFlawlessModelsAreEqual(t *testing.T) {
	t.Parallel()
	tasks := []Task{}
	for i := range 80 {
		tasks = append(tasks, Task{ProjectID: "p", Model: []string{"a", "b"}[i%2], Kind: enums.RunningTask, Calls: 2, TimeMs: 1000})
	}
	if equal := EqualModels(tasks); len(equal) != 1 || equal[0].First.Model != "a" || equal[0].Second.Model != "b" || equal[0].First.MedianTimeMs != 1000 {
		t.Errorf("got %+v", equal)
	}
	if equal := EqualModels(tasks[:30]); len(equal) != 0 {
		t.Errorf("got %+v", equal)
	}
}

func TestTotals(t *testing.T) {
	t.Parallel()
	tasks := []Task{
		{ProjectID: "p", Model: "a", Effort: "high", Kind: enums.BuildingTask, Calls: 4, FailedCalls: 1, RepeatedCalls: 2, ScoredCalls: 2, TotalUsefulness: 100, TimeMs: 10, InputTokens: 1, OutputTokens: 10, CacheReadTokens: 100, CacheWriteTokens: 1000},
		{ProjectID: "p", Model: "a", Effort: "high", Kind: enums.BuildingTask, Calls: 2, TimeMs: 21, OutputTokens: 30},
		{ProjectID: "p", Model: "a", Effort: "low", Kind: enums.BuildingTask, Calls: 1, OutputTokens: 5},
		{ProjectID: "p", Model: "b", Kind: enums.AnsweringTask},
	}
	totals := Totals(tasks)
	if len(totals) != 2 || totals[0].Model != "a" || totals[0].Tasks != 3 || totals[0].Calls != 7 || totals[0].FailedCalls != 1 || totals[0].RepeatedCalls != 2 || totals[0].OutputTokens != 45 || totals[0].InputTokens != 1 || totals[0].CacheReadTokens != 100 || totals[0].CacheWriteTokens != 1000 || len(totals[0].Groups) != 2 {
		t.Fatalf("got %+v", totals)
	}
	if group := totals[0].Groups[0]; group.Effort != "high" || group.Tasks != 2 || group.MedianTimeMs != 16 || group.MedianOutputTokens != 20 || *group.AverageUsefulness != 50 {
		t.Errorf("got %+v", group)
	}
	if totals := Totals(nil); totals == nil || len(totals) != 0 {
		t.Errorf("got %+v", totals)
	}
}
