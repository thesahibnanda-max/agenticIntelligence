package service

import (
	"slices"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/exploration"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/normalization"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/utils"
)

func (s *service) readFilter(filter dto.CallFilter) (repository.CallFilter, error) {
	result := repository.CallFilter{
		ProjectID:     normalization.Text(filter.ProjectID),
		Agent:         normalization.Text(filter.Agent),
		SessionID:     normalization.Text(filter.SessionID),
		Tool:          normalization.Text(filter.Tool),
		Target:        normalization.Text(filter.Target),
		Type:          normalization.Text(filter.Type),
		Model:         normalization.Text(filter.Model),
		Effort:        normalization.Text(filter.Effort),
		Result:        filter.Result,
		Search:        normalization.Text(filter.Search),
		MinTimeMs:     filter.MinTimeMs,
		MaxTimeMs:     filter.MaxTimeMs,
		MinUsefulness: filter.MinUsefulness,
		MaxUsefulness: filter.MaxUsefulness,
	}
	var err error
	if filter.From != "" {
		if result.FromUs, err = utils.TimestampToMicroseconds(filter.From); err != nil {
			return repository.CallFilter{}, err
		}
	}
	if filter.To != "" {
		if result.ToUs, err = utils.TimestampToMicroseconds(filter.To); err != nil {
			return repository.CallFilter{}, err
		}
	}
	return result, nil
}

func (s *service) splitTime(filter repository.CallFilter, buckets uint) (bucketUs int64, startsAt []string) {
	bucketUs = max((filter.ToUs-filter.FromUs+int64(buckets)-1)/int64(buckets), 1)
	for start := filter.FromUs; start < filter.ToUs; start += bucketUs {
		startsAt = append(startsAt, utils.MicrosecondsToTimestamp(start))
	}
	return bucketUs, startsAt
}

func (s *service) readCalls(ordered []repository.OrderedCall) (calls []exploration.Call, isLimited bool) {
	isLimited = len(ordered) > maxOrderedCalls
	ordered = ordered[:min(len(ordered), maxOrderedCalls)]
	calls = make([]exploration.Call, 0, len(ordered))
	for _, call := range ordered {
		calls = append(calls, exploration.Call(call))
	}
	return calls, isLimited
}

func (s *service) toExamples(examples []exploration.Example) []dto.Example {
	result := make([]dto.Example, 0, len(examples))
	for _, example := range examples {
		result = append(result, dto.Example{
			SessionID: example.SessionID,
			TurnID:    example.TurnID,
			AgentID:   example.AgentID,
			ProjectID: example.ProjectID,
			EventID:   example.EventID,
			StartedAt: utils.MicrosecondsToTimestamp(example.StartedAtUs),
		})
	}
	return result
}

func (s *service) durationOf(times []uint64) *dto.Duration {
	if len(times) == 0 {
		return nil
	}
	slices.Sort(times)
	at := func(share int) uint64 { return times[(len(times)*share+99)/100-1] }
	return &dto.Duration{Calls: uint64(len(times)), P50Ms: at(50), P75Ms: at(75), P95Ms: at(95), P99Ms: at(99), MaxMs: times[len(times)-1]}
}
