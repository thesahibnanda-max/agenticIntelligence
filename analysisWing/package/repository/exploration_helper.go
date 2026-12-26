package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/enums"
	"gorm.io/gorm"
)

const (
	maxToolRows = 500
	resultName  = "CASE is_successful WHEN 1 THEN 'SUCCEEDED' WHEN 0 THEN 'FAILED' ELSE 'UNKNOWN' END"
	isCall      = "type NOT IN ('MODEL_RESPONSE', 'USER_PROMPT', 'SESSION_START', 'SESSION_END', 'UNKNOWN')"
	isWasted    = "(is_successful = 0 OR usefulness_percentage <= 25)"
	callNumbers = "COALESCE(SUM(" + isCall + "), 0) AS calls, " +
		"COALESCE(SUM(" + isCall + " AND is_successful = 0), 0) AS failed_calls, " +
		"COALESCE(SUM(" + isCall + " AND usefulness_percentage IS NOT NULL), 0) AS scored_calls, " +
		"COALESCE(SUM(" + isCall + " AND usefulness_percentage <= 25), 0) AS unhelpful_calls, " +
		"COALESCE(SUM(CASE WHEN " + isCall + " THEN usefulness_percentage END), 0) AS total_usefulness, " +
		"COALESCE(SUM(CASE WHEN " + isCall + " THEN time_taken_ms END), 0) AS total_ms, " +
		"COALESCE(SUM(CASE WHEN " + isCall + " AND " + isWasted + " THEN time_taken_ms END), 0) AS wasted_ms, " +
		"COALESCE(SUM(input_tokens), 0) AS input_tokens, COALESCE(SUM(output_tokens), 0) AS output_tokens, " +
		"COALESCE(SUM(cache_read_tokens), 0) AS cache_read_tokens, COALESCE(SUM(cache_write_tokens), 0) AS cache_write_tokens"
	percentiles = "MAX(calls) AS calls, " +
		"MAX(CASE WHEN position = (calls * 50 + 99) / 100 THEN time_taken_ms END) AS p50_ms, " +
		"MAX(CASE WHEN position = (calls * 75 + 99) / 100 THEN time_taken_ms END) AS p75_ms, " +
		"MAX(CASE WHEN position = (calls * 95 + 99) / 100 THEN time_taken_ms END) AS p95_ms, " +
		"MAX(CASE WHEN position = (calls * 99 + 99) / 100 THEN time_taken_ms END) AS p99_ms, " +
		"MAX(time_taken_ms) AS max_ms"
)

func (r *repository) prepareExploration() error {
	if err := r.writer.Exec(`CREATE INDEX IF NOT EXISTS idx_facts_exploration ON facts (started_at_us, type, tool, target, time_taken_ms, is_successful, usefulness_percentage, project_id, agent, session_id, model, effort, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens, turn_id, agent_id, event_id)`).Error; err != nil {
		return fmt.Errorf("create exploration index: %w", err)
	}
	return nil
}

func (r *repository) fieldColumn(field enums.CallField) string {
	if field == enums.ResultField {
		return resultName
	}
	return string(field)
}

func (r *repository) withoutField(filter CallFilter, field enums.CallField) CallFilter {
	switch field {
	case enums.ToolField:
		filter.Tool = ""
	case enums.TargetField:
		filter.Target = ""
	case enums.TypeField:
		filter.Type = ""
	case enums.ModelField:
		filter.Model = ""
	case enums.EffortField:
		filter.Effort = ""
	case enums.ProjectField:
		filter.ProjectID = ""
	case enums.AgentField:
		filter.Agent = ""
	case enums.ResultField:
		filter.Result = ""
	}
	return filter
}

func (r *repository) filterCalls(query *gorm.DB, filter CallFilter) *gorm.DB {
	return r.filterFacts(query, filter).Where(isCall)
}

func (r *repository) filterFacts(query *gorm.DB, filter CallFilter) *gorm.DB {
	for _, field := range []struct{ column, value string }{
		{"project_id", filter.ProjectID},
		{"agent", filter.Agent},
		{"session_id", filter.SessionID},
		{"tool", filter.Tool},
		{"target", filter.Target},
		{"type", filter.Type},
		{"model", filter.Model},
		{"effort", filter.Effort},
	} {
		if field.value != "" {
			query = query.Where(field.column+" = ?", field.value)
		}
	}
	switch filter.Result {
	case enums.SucceededResult:
		query = query.Where("is_successful = 1")
	case enums.FailedResult:
		query = query.Where("is_successful = 0")
	case enums.UnknownResult:
		query = query.Where("is_successful IS NULL")
	}
	if filter.MinTimeMs != nil {
		query = query.Where("time_taken_ms >= ?", *filter.MinTimeMs)
	}
	if filter.MaxTimeMs != nil {
		query = query.Where("time_taken_ms <= ?", *filter.MaxTimeMs)
	}
	if filter.MinUsefulness != nil {
		query = query.Where("usefulness_percentage >= ?", *filter.MinUsefulness)
	}
	if filter.MaxUsefulness != nil {
		query = query.Where("usefulness_percentage <= ?", *filter.MaxUsefulness)
	}
	if filter.FromUs > 0 {
		query = query.Where("started_at_us >= ?", filter.FromUs)
	}
	if filter.ToUs > 0 {
		query = query.Where("started_at_us < ?", filter.ToUs)
	}
	for _, word := range strings.Fields(filter.Search) {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(word) + "%"
		query = query.Where(`(tool LIKE ? ESCAPE '\' OR target LIKE ? ESCAPE '\' OR goal LIKE ? ESCAPE '\')`, pattern, pattern, pattern)
	}
	return query
}

func (r *repository) getOrderedCalls(ctx context.Context, params GetOrderedCallsParams) (calls []OrderedCall, err error) {
	rows, err := r.filterCalls(r.reader.WithContext(ctx), params.Filter).
		Model(&Fact{}).
		Select("event_id, session_id, turn_id, agent_id, project_id, tool, type, target, model, started_at_us, is_successful").
		Order("started_at_us DESC, event_id DESC").
		Limit(int(params.Limit)).
		Rows()
	if err != nil {
		return nil, fmt.Errorf("get calls in order: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			calls, err = nil, fmt.Errorf("get calls in order: %w", closeErr)
		}
	}()
	calls = make([]OrderedCall, 0)
	for rows.Next() {
		var call OrderedCall
		if err := rows.Scan(&call.EventID, &call.SessionID, &call.TurnID, &call.AgentID, &call.ProjectID, &call.Tool, &call.Type, &call.Target, &call.Model, &call.StartedAtUs, &call.IsSuccessful); err != nil {
			return nil, fmt.Errorf("get calls in order: %w", err)
		}
		calls = append(calls, call)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get calls in order: %w", err)
	}
	return calls, nil
}

func (r *repository) splitByTime(filter CallFilter) []CallFilter {
	span := filter.ToUs - filter.FromUs
	if filter.FromUs <= 0 || span < maxReaders {
		return []CallFilter{filter}
	}
	filters := make([]CallFilter, 0, maxReaders)
	for part := range int64(maxReaders) {
		newer := filter
		newer.ToUs = filter.ToUs - span*part/maxReaders
		newer.FromUs = filter.ToUs - span*(part+1)/maxReaders
		filters = append(filters, newer)
	}
	return filters
}
