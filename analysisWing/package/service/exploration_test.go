package service

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
)

const testDayUs = int64(1_798_200_000_000_000)

func randomFacts(random *rand.Rand, count int) []repository.Fact {
	facts := make([]repository.Fact, 0, count)
	for i := range count {
		fact := repository.Fact{
			EventID:     fmt.Sprintf("e%06d", i),
			SessionID:   fmt.Sprintf("s%d", random.IntN(12)),
			TurnID:      fmt.Sprintf("t%d", random.IntN(6)),
			AgentID:     []string{"", "", "sub"}[random.IntN(3)],
			ProjectID:   fmt.Sprintf("p%d", random.IntN(3)),
			Agent:       []string{"CLAUDE_CODE", "CODEX"}[random.IntN(2)],
			Tool:        []string{"Read", "Edit", "Bash", "Bash", "mcp__x__y", "Grep", "Glob", "Write", "WebFetch", "Agent"}[random.IntN(10)],
			StartedAtUs: testDayUs + random.Int64N(86_400_000_000),
			Goal:        []string{"fix 100% of it", "read_file", "", "Login page"}[random.IntN(4)],
			Model:       []string{"claude-opus", "claude-haiku", ""}[random.IntN(3)],
			Effort:      []string{"high", ""}[random.IntN(2)],
		}
		fact.Type = map[string]string{"Bash": "CLI_CALL", "Read": "FILE_READ", "Edit": "FILE_WRITE", "Write": "FILE_WRITE", "Agent": "SUBAGENT_CALL"}[fact.Tool]
		if fact.Type == "" {
			fact.Type = "TOOL_CALL"
		}
		if fact.Tool == "Bash" {
			fact.Target = []string{"go test", "go build", "ls"}[random.IntN(3)]
		}
		if random.IntN(5) == 0 {
			fact.Type, fact.Tool, fact.Target = "MODEL_RESPONSE", "", ""
			fact.InputTokens, fact.OutputTokens = uint64(random.IntN(100)), uint64(random.IntN(1000))
		}
		if random.IntN(10) > 0 {
			fact.TimeTakenMs = new(uint64(random.IntN(400_000) / (1 + random.IntN(5000))))
		}
		if random.IntN(10) > 0 {
			fact.IsSuccessful = new(random.IntN(5) > 0)
		}
		if random.IntN(3) > 0 {
			fact.UsefulnessPercentage = new(uint(random.IntN(101)))
		}
		facts = append(facts, fact)
	}
	return facts
}

func slowMatch(fact repository.Fact, filter dto.CallFilter, onlyCalls bool) bool {
	if onlyCalls && !enums.Type(fact.Type).IsCall() {
		return false
	}
	for _, field := range [][2]string{{filter.ProjectID, fact.ProjectID}, {filter.Agent, fact.Agent}, {filter.SessionID, fact.SessionID}, {filter.Tool, fact.Tool}, {filter.Target, fact.Target}, {filter.Type, fact.Type}, {filter.Model, fact.Model}, {filter.Effort, fact.Effort}} {
		if field[0] != "" && field[0] != field[1] {
			return false
		}
	}
	if filter.Result != "" && filter.Result != slowResult(fact) {
		return false
	}
	if filter.MinTimeMs != nil && (fact.TimeTakenMs == nil || *fact.TimeTakenMs < *filter.MinTimeMs) || filter.MaxTimeMs != nil && (fact.TimeTakenMs == nil || *fact.TimeTakenMs > *filter.MaxTimeMs) {
		return false
	}
	if filter.MinUsefulness != nil && (fact.UsefulnessPercentage == nil || *fact.UsefulnessPercentage < *filter.MinUsefulness) || filter.MaxUsefulness != nil && (fact.UsefulnessPercentage == nil || *fact.UsefulnessPercentage > *filter.MaxUsefulness) {
		return false
	}
	if filter.From != "" && utils.MicrosecondsToTimestamp(fact.StartedAtUs) != "" {
		from, _ := utils.TimestampToMicroseconds(filter.From)
		to, _ := utils.TimestampToMicroseconds(filter.To)
		if fact.StartedAtUs < from || fact.StartedAtUs >= to {
			return false
		}
	}
	for _, word := range strings.Fields(strings.ToLower(filter.Search)) {
		if !strings.Contains(strings.ToLower(fact.Tool), word) && !strings.Contains(strings.ToLower(fact.Target), word) && !strings.Contains(strings.ToLower(fact.Goal), word) {
			return false
		}
	}
	return true
}

func slowResult(fact repository.Fact) enums.CallResult {
	switch {
	case fact.IsSuccessful == nil:
		return enums.UnknownResult
	case *fact.IsSuccessful:
		return enums.SucceededResult
	}
	return enums.FailedResult
}

func slowNumbers(facts []repository.Fact) dto.CallNumbers {
	var numbers dto.CallNumbers
	for _, fact := range facts {
		numbers.InputTokens += fact.InputTokens
		numbers.OutputTokens += fact.OutputTokens
		if !enums.Type(fact.Type).IsCall() {
			continue
		}
		numbers.Calls++
		isBad := fact.IsSuccessful != nil && !*fact.IsSuccessful
		if isBad {
			numbers.FailedCalls++
		}
		if fact.UsefulnessPercentage != nil {
			numbers.ScoredCalls++
			numbers.TotalUsefulness += uint64(*fact.UsefulnessPercentage)
			if *fact.UsefulnessPercentage <= 25 {
				numbers.UnhelpfulCalls++
				isBad = true
			}
		}
		if fact.TimeTakenMs != nil {
			numbers.TotalMs += *fact.TimeTakenMs
			if isBad {
				numbers.WastedMs += *fact.TimeTakenMs
			}
		}
	}
	return numbers
}

func slowDuration(facts []repository.Fact) *dto.Duration {
	times := []uint64{}
	for _, fact := range facts {
		if fact.TimeTakenMs != nil {
			times = append(times, *fact.TimeTakenMs)
		}
	}
	if len(times) == 0 {
		return nil
	}
	slices.Sort(times)
	at := func(share int) uint64 { return times[(len(times)*share+99)/100-1] }
	return &dto.Duration{Calls: uint64(len(times)), P50Ms: at(50), P75Ms: at(75), P95Ms: at(95), P99Ms: at(99), MaxMs: times[len(times)-1]}
}

func newExplorationService(t testing.TB, facts []repository.Fact) Service {
	t.Helper()
	database, err := repository.NewRepository(filepath.Join(t.TempDir(), "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(database, &fakeClient{})
	t.Cleanup(func() { _ = s.Close() })
	for _, fact := range facts {
		if err := database.SaveFact(t.Context(), fact); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func randomFilter(random *rand.Rand) dto.CallFilter {
	filter := dto.CallFilter{}
	pick := func(set func()) {
		if random.IntN(5) == 0 {
			set()
		}
	}
	pick(func() { filter.ProjectID = " p1 " })
	pick(func() { filter.SessionID = "s3" })
	pick(func() { filter.Agent = "CODEX" })
	pick(func() { filter.Tool = "Bash" })
	pick(func() { filter.Target = "go test" })
	pick(func() { filter.Type = "CLI_CALL" })
	pick(func() { filter.Model = "claude-opus" })
	pick(func() { filter.Effort = "high" })
	pick(func() {
		filter.Result = []enums.CallResult{enums.FailedResult, enums.SucceededResult, enums.UnknownResult}[random.IntN(3)]
	})
	pick(func() { filter.MinTimeMs = new(uint64(100)) })
	pick(func() { filter.MaxTimeMs = new(uint64(5000)) })
	pick(func() { filter.MinUsefulness = new(uint(20)) })
	pick(func() { filter.MaxUsefulness = new(uint(90)) })
	pick(func() {
		filter.Search = []string{"100%", "read_", "LOGIN page", "o", `\`, "'"}[random.IntN(6)]
	})
	return filter
}

func TestExplorationAgreesWithSlowCounting(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(1, 2))
	facts := randomFacts(random, 3000)
	s := newExplorationService(t, facts)
	for round := range 60 {
		filter := randomFilter(random)
		from := testDayUs + random.Int64N(40_000_000_000)
		to := from + 1 + random.Int64N(50_000_000_000)
		filter.From, filter.To = utils.MicrosecondsToTimestamp(from), utils.MicrosecondsToTimestamp(to)
		clean := filter
		clean.ProjectID = strings.TrimSpace(filter.ProjectID)
		matching, calls := []repository.Fact{}, []repository.Fact{}
		sessions := map[string]bool{}
		for _, fact := range facts {
			if slowMatch(fact, clean, false) {
				matching = append(matching, fact)
				sessions[fact.SessionID] = true
			}
			if slowMatch(fact, clean, true) {
				calls = append(calls, fact)
			}
		}

		summary, err := s.GetSummary(t.Context(), dto.GetSummaryRequest{Filter: filter})
		if err != nil {
			t.Fatal(err)
		}
		if want := slowNumbers(matching); summary.Current.Numbers != want || summary.Current.Sessions != uint64(len(sessions)) {
			t.Fatalf("round %d %+v: got %+v, want %+v", round, filter, summary.Current, want)
		}

		slices.SortFunc(calls, func(a, b repository.Fact) int {
			return cmp.Or(cmp.Compare(b.StartedAtUs, a.StartedAtUs), strings.Compare(b.EventID, a.EventID))
		})
		found := []string{}
		for offset := uint(0); ; offset += 100 {
			page, err := s.SearchCalls(t.Context(), dto.SearchCallsRequest{Filter: filter, Offset: offset, Limit: 100})
			if err != nil || page.Total != uint64(len(calls)) {
				t.Fatalf("got total %d and %v, want %d", page.Total, err, len(calls))
			}
			for _, call := range page.Calls {
				found = append(found, call.EventID)
			}
			if len(page.Calls) < 100 {
				break
			}
		}
		want := []string{}
		for _, call := range calls {
			want = append(want, call.EventID)
		}
		if !slices.Equal(found, want) {
			t.Fatalf("search found %d calls, want %d", len(found), len(want))
		}

		buckets := 1 + random.IntN(30)
		width := (to - from + int64(buckets) - 1) / int64(buckets)
		series, err := s.GetSeries(t.Context(), dto.GetSeriesRequest{Filter: filter, Buckets: uint(buckets)})
		if err != nil || len(series.Series) != 1 {
			t.Fatalf("got %d series and %v", len(series.Series), err)
		}
		durations, err := s.GetDurations(t.Context(), dto.GetDurationsRequest{Filter: filter, Buckets: uint(buckets)})
		if err != nil {
			t.Fatal(err)
		}
		heatmap, err := s.GetHeatmap(t.Context(), dto.GetHeatmapRequest{Filter: filter, Buckets: uint(buckets)})
		if err != nil {
			t.Fatal(err)
		}
		for bucket := range series.StartsAt {
			inside := func(facts []repository.Fact) []repository.Fact {
				result := []repository.Fact{}
				for _, fact := range facts {
					if (fact.StartedAtUs-from)/width == int64(bucket) {
						result = append(result, fact)
					}
				}
				return result
			}
			if want := slowNumbers(inside(matching)); series.Series[0].Numbers[bucket] != want {
				t.Fatalf("part %d: got %+v, want %+v", bucket, series.Series[0].Numbers[bucket], want)
			}
			if want := slowDuration(inside(calls)); !reflect.DeepEqual(durations.Durations[bucket], want) {
				t.Fatalf("part %d: got %+v, want %+v", bucket, durations.Durations[bucket], want)
			}
			bands := make([]uint64, len(heatmap.LimitsMs)+1)
			for _, fact := range inside(calls) {
				if fact.TimeTakenMs != nil {
					band, _ := slices.BinarySearch(heatmap.LimitsMs, *fact.TimeTakenMs+1)
					bands[band]++
				}
			}
			if !slices.Equal(heatmap.Calls[bucket], bands) {
				t.Fatalf("part %d: got %v, want %v", bucket, heatmap.Calls[bucket], bands)
			}
		}

		facets, err := s.GetFacets(t.Context(), dto.GetFacetsRequest{Filter: filter})
		if err != nil {
			t.Fatal(err)
		}
		for _, facet := range facets.Facets {
			if facet.Field != enums.ResultField && facet.Field != enums.ModelField && facet.Field != enums.AgentField {
				continue
			}
			without := clean
			without.Result, without.Model = map[bool]enums.CallResult{true: "", false: clean.Result}[facet.Field == enums.ResultField], map[bool]string{true: "", false: clean.Model}[facet.Field == enums.ModelField]
			if facet.Field == enums.AgentField {
				without.Agent = ""
			}
			counts := map[string]uint64{}
			for _, fact := range facts {
				if slowMatch(fact, without, true) {
					switch facet.Field {
					case enums.ResultField:
						counts[string(slowResult(fact))]++
					case enums.AgentField:
						counts[fact.Agent]++
					default:
						counts[fact.Model]++
					}
				}
			}
			got := map[string]uint64{}
			for _, value := range facet.Values {
				got[value.Value] = value.Calls
			}
			if !reflect.DeepEqual(got, counts) {
				t.Fatalf("%s: got %v, want %v", facet.Field, got, counts)
			}
		}

		only, err := s.GetFacets(t.Context(), dto.GetFacetsRequest{Filter: filter, Fields: []enums.CallField{enums.AgentField}})
		if err != nil || len(only.Facets) != 1 || !reflect.DeepEqual(only.Facets[0], facets.Facets[len(facets.Facets)-1]) {
			t.Fatalf("got %+v and %v", only, err)
		}

		tools, err := s.GetTools(t.Context(), dto.GetToolsRequest{Filter: filter, ByTarget: round%2 == 0})
		if err != nil {
			t.Fatal(err)
		}
		var total uint64
		for _, tool := range tools.Tools {
			same := []repository.Fact{}
			for _, call := range calls {
				if call.Tool == tool.Tool && (round%2 != 0 || call.Target == tool.Target) {
					same = append(same, call)
				}
			}
			total += tool.Numbers.Calls
			if want := slowNumbers(same); tool.Numbers != want || !reflect.DeepEqual(tool.Duration, slowDuration(same)) {
				t.Fatalf("%s %s: got %+v, want %+v", tool.Tool, tool.Target, tool, want)
			}
		}
		if total != uint64(len(calls)) {
			t.Fatalf("tools add up to %d calls, want %d", total, len(calls))
		}
	}
}

func TestGroupedSeriesAddUp(t *testing.T) {
	t.Parallel()
	facts := randomFacts(rand.New(rand.NewPCG(3, 4)), 1500)
	s := newExplorationService(t, facts)
	filter := dto.CallFilter{From: utils.MicrosecondsToTimestamp(testDayUs), To: utils.MicrosecondsToTimestamp(testDayUs + 86_400_000_000)}
	for _, field := range []enums.CallField{enums.ToolField, enums.TargetField, enums.ModelField, enums.ResultField, enums.ProjectField, enums.TypeField, enums.EffortField, enums.AgentField} {
		response, err := s.GetSeries(t.Context(), dto.GetSeriesRequest{Filter: filter, GroupBy: field, Buckets: 24})
		if err != nil {
			t.Fatal(err)
		}
		var sum dto.CallNumbers
		for i, series := range response.Series {
			if series.IsOther != (i == maxSeries) || len(series.Numbers) != len(response.StartsAt) {
				t.Errorf("%s: series %d is %q with %d parts", field, i, series.Name, len(series.Numbers))
			}
			for _, numbers := range series.Numbers {
				sum.Calls += numbers.Calls
				sum.FailedCalls += numbers.FailedCalls
			}
		}
		want := slowNumbers(facts)
		if sum.Calls != want.Calls || sum.FailedCalls != want.FailedCalls {
			t.Errorf("%s: got %d calls and %d failed, want %d and %d", field, sum.Calls, sum.FailedCalls, want.Calls, want.FailedCalls)
		}
	}
}

func TestEmptyDatabaseIsNoProblem(t *testing.T) {
	t.Parallel()
	s := newExplorationService(t, nil)
	filter := dto.CallFilter{From: "2026-12-24T00:00:00Z", To: "2026-12-25T00:00:00Z"}
	for name, ask := range map[string]func() error{
		"search":  func() error { _, err := s.SearchCalls(t.Context(), dto.SearchCallsRequest{}); return err },
		"facets":  func() error { _, err := s.GetFacets(t.Context(), dto.GetFacetsRequest{}); return err },
		"summary": func() error { _, err := s.GetSummary(t.Context(), dto.GetSummaryRequest{}); return err },
		"series": func() error {
			_, err := s.GetSeries(t.Context(), dto.GetSeriesRequest{Filter: filter, Buckets: 3})
			return err
		},
		"durations": func() error {
			_, err := s.GetDurations(t.Context(), dto.GetDurationsRequest{Filter: filter, Buckets: 3})
			return err
		},
		"heatmap": func() error {
			_, err := s.GetHeatmap(t.Context(), dto.GetHeatmapRequest{Filter: filter, Buckets: 3})
			return err
		},
		"tools": func() error { _, err := s.GetTools(t.Context(), dto.GetToolsRequest{}); return err },
		"flow":  func() error { _, err := s.GetFlow(t.Context(), dto.GetFlowRequest{}); return err },
		"funnel": func() error {
			_, err := s.ComputeFunnel(t.Context(), dto.ComputeFunnelRequest{Steps: []dto.FunnelStep{{Tool: "a"}, {Tool: "b"}}})
			return err
		},
	} {
		if err := ask(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestBrokenExplorationRequestsAreRefused(t *testing.T) {
	t.Parallel()
	s := newExplorationService(t, nil)
	two := []dto.FunnelStep{{Tool: "a"}, {Tool: "b"}}
	for name, ask := range map[string]func() error{
		"order": func() error { _, err := s.SearchCalls(t.Context(), dto.SearchCallsRequest{Order: "x"}); return err },
		"limit": func() error { _, err := s.SearchCalls(t.Context(), dto.SearchCallsRequest{Limit: 101}); return err },
		"time": func() error {
			_, err := s.GetSummary(t.Context(), dto.GetSummaryRequest{Filter: dto.CallFilter{From: "yesterday"}})
			return err
		},
		"backwards": func() error {
			_, err := s.GetSummary(t.Context(), dto.GetSummaryRequest{Filter: dto.CallFilter{From: "2026-12-25T00:00:00Z", To: "2026-12-24T00:00:00Z"}})
			return err
		},
		"no time": func() error { _, err := s.GetSeries(t.Context(), dto.GetSeriesRequest{Buckets: 5}); return err },
		"many buckets": func() error {
			_, err := s.GetHeatmap(t.Context(), dto.GetHeatmapRequest{Filter: dto.CallFilter{From: "2026-12-24T00:00:00Z", To: "2026-12-25T00:00:00Z"}, Buckets: 501})
			return err
		},
		"group": func() error {
			_, err := s.GetSeries(t.Context(), dto.GetSeriesRequest{GroupBy: "goal; DROP TABLE facts", Filter: dto.CallFilter{From: "2026-12-24T00:00:00Z", To: "2026-12-25T00:00:00Z"}, Buckets: 5})
			return err
		},
		"one step": func() error {
			_, err := s.ComputeFunnel(t.Context(), dto.ComputeFunnelRequest{Steps: two[:1]})
			return err
		},
		"empty step": func() error {
			_, err := s.ComputeFunnel(t.Context(), dto.ComputeFunnelRequest{Steps: []dto.FunnelStep{{Tool: "a"}, {Tool: " "}}})
			return err
		},
		"scope": func() error {
			_, err := s.ComputeFunnel(t.Context(), dto.ComputeFunnelRequest{Steps: two, Scope: "x"})
			return err
		},
		"facet field": func() error {
			_, err := s.GetFacets(t.Context(), dto.GetFacetsRequest{Fields: []enums.CallField{"goal"}})
			return err
		},
		"depth": func() error { _, err := s.GetFlow(t.Context(), dto.GetFlowRequest{Depth: 9}); return err },
	} {
		if err := ask(); err == nil || strings.Contains(err.Error(), "SQL") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestManyCallsAreFast(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	random := rand.New(rand.NewPCG(5, 6))
	facts := randomFacts(random, 200_000)
	for i := range facts {
		facts[i].SessionID = fmt.Sprintf("s%d", i/80)
	}
	path := filepath.Join(t.TempDir(), "analysis.db")
	database, err := repository.NewRepository(path)
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(database, &fakeClient{})
	defer func() { _ = s.Close() }()
	fillQuickly(t, path, facts)
	filter := dto.CallFilter{From: utils.MicrosecondsToTimestamp(testDayUs), To: utils.MicrosecondsToTimestamp(testDayUs + 86_400_000_000)}
	for name, ask := range map[string]func() error{
		"search": func() error {
			_, err := s.SearchCalls(t.Context(), dto.SearchCallsRequest{Filter: filter, Limit: 100})
			return err
		},
		"deep": func() error {
			_, err := s.SearchCalls(t.Context(), dto.SearchCallsRequest{Filter: filter, Limit: 100, Offset: 150_000})
			return err
		},
		"facets":  func() error { _, err := s.GetFacets(t.Context(), dto.GetFacetsRequest{Filter: filter}); return err },
		"summary": func() error { _, err := s.GetSummary(t.Context(), dto.GetSummaryRequest{Filter: filter}); return err },
		"series": func() error {
			_, err := s.GetSeries(t.Context(), dto.GetSeriesRequest{Filter: filter, GroupBy: "tool", Buckets: 60})
			return err
		},
		"durations": func() error {
			_, err := s.GetDurations(t.Context(), dto.GetDurationsRequest{Filter: filter, Buckets: 60})
			return err
		},
		"heatmap": func() error {
			_, err := s.GetHeatmap(t.Context(), dto.GetHeatmapRequest{Filter: filter, Buckets: 60})
			return err
		},
		"tools": func() error {
			_, err := s.GetTools(t.Context(), dto.GetToolsRequest{Filter: filter, ByTarget: true})
			return err
		},
		"flow": func() error { _, err := s.GetFlow(t.Context(), dto.GetFlowRequest{Filter: filter}); return err },
		"funnel": func() error {
			_, err := s.ComputeFunnel(t.Context(), dto.ComputeFunnelRequest{Filter: filter, Steps: []dto.FunnelStep{{Tool: "Read"}, {Tool: "Edit"}, {Tool: "Bash", Result: enums.SucceededResult}}})
			return err
		},
	} {
		started := time.Now()
		if err := ask(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		took := time.Since(started)
		t.Logf("%-10s %4d ms", name, took.Milliseconds())
		if took > 5*time.Second {
			t.Errorf("%s took %s", name, took)
		}
	}
}

func TestSessionsAgreeWithSlowCounting(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(9, 10))
	facts := randomFacts(random, 1500)
	s := newExplorationService(t, facts)
	for range 40 {
		filter := randomFilter(random)
		clean := filter
		clean.ProjectID = strings.TrimSpace(filter.ProjectID)
		bySession, goals := map[string][]repository.Fact{}, map[string]repository.Fact{}
		for _, fact := range facts {
			if slowMatch(fact, clean, true) {
				bySession[fact.SessionID] = append(bySession[fact.SessionID], fact)
			}
			if first, isKnown := goals[fact.SessionID]; fact.Goal != "" && (!isKnown || fact.StartedAtUs < first.StartedAtUs) {
				goals[fact.SessionID] = fact
			}
		}
		order := []enums.SessionOrder{enums.NewestSessionFirst, enums.LongestSessionFirst, enums.MostFailedSessionFirst}[random.IntN(3)]
		response, err := s.SearchSessions(t.Context(), dto.SearchSessionsRequest{Filter: filter, Order: order, Limit: 100})
		if err != nil || response.Total != uint64(len(bySession)) || len(response.Sessions) != len(bySession) {
			t.Fatalf("got %d of %d sessions and %v, want %d", len(response.Sessions), response.Total, err, len(bySession))
		}
		for i, session := range response.Sessions {
			tasks, projects, agents := map[string]bool{}, map[string]bool{}, map[string]bool{}
			for _, fact := range bySession[session.SessionID] {
				tasks[fact.TurnID+"/"+fact.AgentID], projects[fact.ProjectID], agents[fact.Agent] = true, true, true
			}
			if want := slowNumbers(bySession[session.SessionID]); session.Numbers != want || session.Goal != goals[session.SessionID].Goal || session.Tasks != uint64(len(tasks)) || len(session.ProjectIDs) != len(projects) || len(session.Agents) != len(agents) || slices.Contains(session.Models, "") {
				t.Fatalf("got %+v, want %+v", session, want)
			}
			if i > 0 {
				previous := response.Sessions[i-1]
				if order == enums.NewestSessionFirst && previous.StartedAt < session.StartedAt || order == enums.LongestSessionFirst && previous.Numbers.TotalMs < session.Numbers.TotalMs || order == enums.MostFailedSessionFirst && previous.Numbers.FailedCalls < session.Numbers.FailedCalls {
					t.Fatalf("wrong order %s", order)
				}
			}
		}
	}
	if _, err := s.SearchSessions(t.Context(), dto.SearchSessionsRequest{Order: "x"}); err == nil {
		t.Error("the order must be checked")
	}
}

func TestFindingsAgreeWithSlowMatching(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(11, 12))
	facts := []repository.Fact{}
	for _, fact := range randomFacts(random, 900) {
		if enums.Type(fact.Type).IsCall() {
			facts = append(facts, fact)
		}
	}
	s := newExplorationService(t, facts)
	findings, proof := []repository.Finding{}, map[string][]repository.Fact{}
	for i := range 60 {
		finding := repository.Finding{Rule: "rule", ProjectID: "p1", Subject: fmt.Sprintf("subject %d", i), Models: []string{}, WastedMs: uint64(random.IntN(1000))}
		for _, position := range random.Perm(len(facts))[:1+random.IntN(4)] {
			finding.EventIDs = append(finding.EventIDs, facts[position].EventID)
			proof[finding.Subject] = append(proof[finding.Subject], facts[position])
		}
		findings = append(findings, finding)
	}
	tip := repository.Finding{Rule: "tip", ProjectID: "p1", Subject: "tip", Models: []string{"claude-opus", "claude-haiku"}}
	findings = append(findings, tip)
	if err := s.(*service).repository.SaveProjectFindings(t.Context(), repository.SaveProjectFindingsParams{ProjectID: "p1", Findings: findings}); err != nil {
		t.Fatal(err)
	}
	for round := range 60 {
		filter := randomFilter(random)
		if round == 0 {
			filter = dto.CallFilter{}
		}
		clean := filter
		clean.ProjectID = strings.TrimSpace(filter.ProjectID)
		want := map[string]int{}
		for subject, proving := range proof {
			agents := map[string]bool{}
			isFound := false
			for _, fact := range proving {
				agents[fact.Agent] = true
				isFound = isFound || slowMatch(fact, clean, true)
			}
			if isFound {
				want[subject] = len(agents)
			}
		}
		if filter == (dto.CallFilter{}) || slices.ContainsFunc(facts, func(fact repository.Fact) bool {
			return fact.ProjectID == "p1" && slices.Contains(tip.Models, fact.Model) && slowMatch(fact, clean, true)
		}) {
			want["tip"] = 0
		}
		response, err := s.SearchFindings(t.Context(), dto.SearchFindingsRequest{Filter: filter, Limit: 100})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]int{}
		for i, finding := range response.Findings {
			got[finding.Subject] = len(finding.Agents)
			if len(finding.EventIDs) != len(proof[finding.Subject]) || i > 0 && response.Findings[i-1].WastedMs < finding.WastedMs {
				t.Fatalf("got %+v", finding)
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round %d %+v: got %v, want %v", round, filter, got, want)
		}
	}
	first, err := s.SearchFindings(t.Context(), dto.SearchFindingsRequest{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DismissFinding(t.Context(), dto.DismissFindingRequest{FindingID: first.Findings[0].FindingID}); err != nil {
		t.Fatal(err)
	}
	if left, err := s.SearchFindings(t.Context(), dto.SearchFindingsRequest{Limit: 100}); err != nil || len(left.Findings) != 60 {
		t.Errorf("got %d findings and %v", len(left.Findings), err)
	}
}

func TestOrderedCallsAreCompleteAndInOrder(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(13, 14))
	facts := randomFacts(random, 1200)
	s := newExplorationService(t, facts)
	for range 40 {
		from := testDayUs + random.Int64N(40_000_000_000)
		filter := dto.CallFilter{From: utils.MicrosecondsToTimestamp(from), To: utils.MicrosecondsToTimestamp(from + 1 + random.Int64N(50_000_000_000))}
		want := []repository.Fact{}
		for _, fact := range facts {
			if slowMatch(fact, filter, true) {
				want = append(want, fact)
			}
		}
		slices.SortFunc(want, func(a, b repository.Fact) int {
			return cmp.Or(cmp.Compare(b.StartedAtUs, a.StartedAtUs), strings.Compare(b.EventID, a.EventID))
		})
		limit := 1 + random.IntN(1500)
		read, err := s.(*service).readFilter(filter)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.(*service).repository.GetOrderedCalls(t.Context(), repository.GetOrderedCallsParams{Filter: read, Limit: uint(limit)})
		if err != nil || !slices.EqualFunc(got, want[:min(len(want), limit)], func(call repository.OrderedCall, fact repository.Fact) bool { return call.EventID == fact.EventID }) {
			t.Fatalf("got %d calls and %v, want %d", len(got), err, min(len(want), limit))
		}
	}
}
