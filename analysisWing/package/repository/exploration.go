package repository

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"gorm.io/gorm"
)

type SearchCallsParams struct {
	Filter CallFilter
	Order  enums.CallOrder
	Offset uint
	Limit  uint
}

type SearchSessionsParams struct {
	Filter CallFilter
	Order  enums.SessionOrder
	Offset uint
	Limit  uint
}

type SearchFindingsParams struct {
	Filter CallFilter
	Offset uint
	Limit  uint
}

type GetFacetParams struct {
	Filter CallFilter
	Field  enums.CallField
	Limit  uint
}

type GetSeriesParams struct {
	Filter   CallFilter
	GroupBy  enums.CallField
	BucketUs int64
}

type GetHeatmapParams struct {
	Filter   CallFilter
	BucketUs int64
	BandsMs  []uint64
}

type GetToolNumbersParams struct {
	Filter   CallFilter
	ByTarget bool
}

type GetOrderedCallsParams struct {
	Filter CallFilter
	Limit  uint
}

func (r *repository) SearchCalls(ctx context.Context, params SearchCallsParams) ([]Fact, error) {
	query := r.filterCalls(r.reader.WithContext(ctx), params.Filter)
	switch params.Order {
	case enums.SlowestFirst:
		query = query.Order("time_taken_ms IS NULL, time_taken_ms DESC, started_at_us DESC, event_id DESC")
	case enums.OldestFirst:
		query = query.Order("started_at_us, event_id")
	default:
		query = query.Order("started_at_us DESC, event_id DESC")
	}
	facts := make([]Fact, 0)
	if err := query.Offset(int(params.Offset)).Limit(r.limitOrDefault(params.Limit)).Find(&facts).Error; err != nil {
		return nil, fmt.Errorf("search calls: %w", err)
	}
	return facts, nil
}

func (r *repository) GetFacet(ctx context.Context, params GetFacetParams) ([]FacetValue, error) {
	values := make([]FacetValue, 0)
	column := r.fieldColumn(params.Field)
	if err := r.filterCalls(r.reader.WithContext(ctx), r.withoutField(params.Filter, params.Field)).
		Model(&Fact{}).
		Select(column + " AS value, COUNT(*) AS calls").
		Group(column).
		Order("calls DESC, value").
		Limit(r.limitOrDefault(params.Limit)).
		Scan(&values).Error; err != nil {
		return nil, fmt.Errorf("get counts by %s: %w", params.Field, err)
	}
	return values, nil
}

func (r *repository) GetNumbers(ctx context.Context, filter CallFilter) (Numbers, error) {
	var numbers Numbers
	if err := r.filterFacts(r.reader.WithContext(ctx), filter).
		Model(&Fact{}).
		Select("COUNT(DISTINCT session_id) AS sessions, " + callNumbers).
		Scan(&numbers).Error; err != nil {
		return Numbers{}, fmt.Errorf("get numbers: %w", err)
	}
	return numbers, nil
}

func (r *repository) CountCalls(ctx context.Context, filter CallFilter) (uint64, error) {
	var calls uint64
	if err := r.filterCalls(r.reader.WithContext(ctx), filter).
		Model(&Fact{}).
		Select("COUNT(*)").
		Scan(&calls).Error; err != nil {
		return 0, fmt.Errorf("count calls: %w", err)
	}
	return calls, nil
}

func (r *repository) GetSeries(ctx context.Context, params GetSeriesParams) ([]SeriesRow, error) {
	name := "''"
	query := r.filterFacts(r.reader.WithContext(ctx), params.Filter)
	if params.GroupBy != "" {
		name = r.fieldColumn(params.GroupBy)
		if params.GroupBy != enums.ModelField && params.GroupBy != enums.AgentField && params.GroupBy != enums.ProjectField && params.GroupBy != enums.EffortField {
			query = r.filterCalls(r.reader.WithContext(ctx), params.Filter)
		}
	}
	rows := make([]SeriesRow, 0)
	if err := query.
		Model(&Fact{}).
		Select("(started_at_us - ?) / ? AS bucket, "+name+" AS name, "+callNumbers, params.Filter.FromUs, params.BucketUs).
		Group("bucket, name").
		Order("bucket, name").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("get numbers over time: %w", err)
	}
	return rows, nil
}

func (r *repository) GetDurations(ctx context.Context, params GetSeriesParams) ([]DurationRow, error) {
	ranked := r.filterCalls(r.reader, params.Filter).
		Model(&Fact{}).
		Where("time_taken_ms IS NOT NULL").
		Select("(started_at_us - ?) / ? AS bucket, time_taken_ms, ROW_NUMBER() OVER (PARTITION BY (started_at_us - ?) / ? ORDER BY time_taken_ms) AS position, COUNT(*) OVER (PARTITION BY (started_at_us - ?) / ?) AS calls",
			params.Filter.FromUs, params.BucketUs, params.Filter.FromUs, params.BucketUs, params.Filter.FromUs, params.BucketUs)
	rows := make([]DurationRow, 0)
	if err := r.reader.WithContext(ctx).
		Table("(?) AS ranked", ranked).
		Select("bucket, " + percentiles).
		Group("bucket").
		Order("bucket").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("get times taken over time: %w", err)
	}
	return rows, nil
}

func (r *repository) GetHeatmap(ctx context.Context, params GetHeatmapParams) ([]HeatmapRow, error) {
	band := "CASE"
	arguments := []interface{}{params.Filter.FromUs, params.BucketUs}
	for i, limit := range params.BandsMs {
		band += fmt.Sprintf(" WHEN time_taken_ms < ? THEN %d", i)
		arguments = append(arguments, limit)
	}
	band += fmt.Sprintf(" ELSE %d END", len(params.BandsMs))
	rows := make([]HeatmapRow, 0)
	if err := r.filterCalls(r.reader.WithContext(ctx), params.Filter).
		Model(&Fact{}).
		Where("time_taken_ms IS NOT NULL").
		Select("(started_at_us - ?) / ? AS bucket, "+band+" AS band, COUNT(*) AS calls", arguments...).
		Group("bucket, band").
		Order("bucket, band").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("get heatmap: %w", err)
	}
	return rows, nil
}

func (r *repository) GetToolNumbers(ctx context.Context, params GetToolNumbersParams) ([]ToolRow, error) {
	fields, group := "tool, '' AS target", "tool"
	if params.ByTarget {
		fields, group = "tool, target", "tool, target"
	}
	rows := make([]ToolRow, 0)
	if err := r.filterCalls(r.reader.WithContext(ctx), params.Filter).
		Model(&Fact{}).
		Select(fields + ", " + callNumbers).
		Group(group).
		Order("calls DESC, tool, target").
		Limit(maxToolRows).
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("get numbers by tool: %w", err)
	}
	return rows, nil
}

func (r *repository) GetToolTimes(ctx context.Context, params GetToolNumbersParams) (times []ToolTime, err error) {
	target := "''"
	if params.ByTarget {
		target = "target"
	}
	rows, err := r.filterCalls(r.reader.WithContext(ctx), params.Filter).
		Model(&Fact{}).
		Where("time_taken_ms IS NOT NULL").
		Select("tool, " + target + " AS target, time_taken_ms").
		Rows()
	if err != nil {
		return nil, fmt.Errorf("get times taken by tool: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			times, err = nil, fmt.Errorf("get times taken by tool: %w", closeErr)
		}
	}()
	times = make([]ToolTime, 0)
	for rows.Next() {
		var time ToolTime
		if err := rows.Scan(&time.Tool, &time.Target, &time.TimeTakenMs); err != nil {
			return nil, fmt.Errorf("get times taken by tool: %w", err)
		}
		times = append(times, time)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get times taken by tool: %w", err)
	}
	return times, nil
}

func (r *repository) GetOrderedCalls(ctx context.Context, params GetOrderedCallsParams) ([]OrderedCall, error) {
	filters := r.splitByTime(params.Filter)
	parts, problems := make([][]OrderedCall, len(filters)), make([]error, len(filters))
	var loading sync.WaitGroup
	for i, filter := range filters {
		loading.Go(func() {
			parts[i], problems[i] = r.getOrderedCalls(ctx, GetOrderedCallsParams{Filter: filter, Limit: params.Limit})
		})
	}
	loading.Wait()
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	calls := slices.Concat(parts...)
	return calls[:min(len(calls), int(params.Limit))], nil
}

func (r *repository) SearchSessions(ctx context.Context, params SearchSessionsParams) (sessions []SessionRow, total uint64, err error) {
	order := "MIN(started_at_us) DESC, session_id DESC"
	switch params.Order {
	case enums.LongestSessionFirst:
		order = "COALESCE(SUM(time_taken_ms), 0) DESC, " + order
	case enums.MostFailedSessionFirst:
		order = "COALESCE(SUM(is_successful = 0), 0) DESC, " + order
	}
	sessionIDs := make([]string, 0)
	if err := r.filterCalls(r.reader.WithContext(ctx), params.Filter).
		Model(&Fact{}).
		Select("session_id").
		Group("session_id").
		Order(order).
		Offset(int(params.Offset)).
		Limit(r.limitOrDefault(params.Limit)).
		Scan(&sessionIDs).Error; err != nil {
		return nil, 0, fmt.Errorf("search sessions: %w", err)
	}
	if err := r.filterCalls(r.reader.WithContext(ctx), params.Filter).
		Model(&Fact{}).
		Select("COUNT(DISTINCT session_id)").
		Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count sessions: %w", err)
	}

	found := make([]SessionRow, 0, len(sessionIDs))
	if err := r.filterCalls(r.reader.WithContext(ctx), params.Filter).
		Model(&Fact{}).
		Select("session_id, json_group_array(DISTINCT project_id) AS project_ids, json_group_array(DISTINCT model) AS models, json_group_array(DISTINCT agent) AS agents, "+
			"MIN(started_at_us) AS started_at_us, MAX(started_at_us + COALESCE(time_taken_ms, 0) * 1000) AS ended_at_us, "+
			"COUNT(DISTINCT turn_id || '/' || agent_id) AS tasks, "+callNumbers).
		Where("session_id IN ?", sessionIDs).
		Group("session_id").
		Find(&found).Error; err != nil {
		return nil, 0, fmt.Errorf("get numbers of sessions: %w", err)
	}
	positions := map[string]int{}
	for i, sessionID := range sessionIDs {
		positions[sessionID] = i
	}
	sessions = slices.SortedFunc(slices.Values(found), func(a, b SessionRow) int {
		return cmp.Compare(positions[a.SessionID], positions[b.SessionID])
	})

	goals := make([]SessionGoal, 0, len(sessions))
	if err := r.reader.WithContext(ctx).
		Model(&Fact{}).
		Select("session_id, goal, MIN(started_at_us) AS started_at_us").
		Where("session_id IN ? AND goal <> ''", sessionIDs).
		Group("session_id").
		Scan(&goals).Error; err != nil {
		return nil, 0, fmt.Errorf("get goals of sessions: %w", err)
	}
	goalOf := map[string]string{}
	for _, goal := range goals {
		goalOf[goal.SessionID] = goal.Goal
	}
	for i := range sessions {
		sessions[i].Goal = goalOf[sessions[i].SessionID]
	}
	return sessions, total, nil
}

func (r *repository) SearchFindings(ctx context.Context, params SearchFindingsParams) ([]Finding, error) {
	findings := make([]Finding, 0)
	err := r.reader.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Where("id NOT IN (SELECT finding_id FROM dismissed_findings)")
		if params.Filter != (CallFilter{}) {
			matching := r.filterCalls(tx.Session(&gorm.Session{NewDB: true}).Model(&Fact{}), params.Filter).
				Joins("JOIN finding_events ON finding_events.event_id = facts.event_id").
				Where("finding_events.finding_id = findings.id").
				Select("1")
			related := r.filterCalls(tx.Session(&gorm.Session{NewDB: true}).Model(&Fact{}), params.Filter).
				Where("facts.project_id = findings.project_id AND facts.model IN (SELECT value FROM json_each(findings.models))").
				Select("1")
			query = query.Where("EXISTS (?) OR (NOT EXISTS (SELECT 1 FROM finding_events WHERE finding_id = findings.id) AND EXISTS (?))", matching, related)
		}
		if err := query.
			Order("wasted_ms DESC, id").
			Offset(int(params.Offset)).
			Limit(r.limitOrDefault(params.Limit)).
			Find(&findings).Error; err != nil {
			return fmt.Errorf("search findings: %w", err)
		}
		return r.loadEventIDs(tx, findings)
	})
	if err != nil {
		return nil, err
	}
	return findings, nil
}

func (r *repository) GetFindingAgents(ctx context.Context, findingIDs []string) ([]FindingAgent, error) {
	agents := make([]FindingAgent, 0)
	if err := r.reader.WithContext(ctx).
		Model(&Fact{}).
		Distinct("finding_events.finding_id, facts.agent").
		Joins("JOIN finding_events ON finding_events.event_id = facts.event_id").
		Where("finding_events.finding_id IN ?", findingIDs).
		Order("finding_events.finding_id, facts.agent").
		Scan(&agents).Error; err != nil {
		return nil, fmt.Errorf("get agents of findings: %w", err)
	}
	return agents, nil
}
