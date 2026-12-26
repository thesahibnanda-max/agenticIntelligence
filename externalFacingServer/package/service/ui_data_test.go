package service

import (
	"context"
	"fmt"
	"testing"

	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	intelligenceWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/intelligenceWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
)

type fakeAnalysisWing struct {
	analysisWingClient.AnalysisWingClient
	err    error
	search analysisWingClient.SearchCallsRequest
	funnel analysisWingClient.ComputeFunnelRequest
}

func (c *fakeAnalysisWing) SearchCalls(_ context.Context, request analysisWingClient.SearchCallsRequest) (analysisWingClient.SearchCallsResponse, error) {
	c.search = request
	return analysisWingClient.SearchCallsResponse{Calls: []analysisWingClient.Fact{{EventID: "e", ProjectID: "gone", Tool: "Read"}}, Total: 9}, c.err
}

func (c *fakeAnalysisWing) ComputeFunnel(_ context.Context, request analysisWingClient.ComputeFunnelRequest) (analysisWingClient.ComputeFunnelResponse, error) {
	c.funnel = request
	return analysisWingClient.ComputeFunnelResponse{Considered: 4, Steps: []analysisWingClient.FunnelStepResult{{Reached: 3, StoppedExamples: []analysisWingClient.Example{{SessionID: "s"}}}}}, c.err
}

func (c *fakeAnalysisWing) GetTools(context.Context, analysisWingClient.GetToolsRequest) (analysisWingClient.GetToolsResponse, error) {
	return analysisWingClient.GetToolsResponse{Tools: []analysisWingClient.ToolNumbers{{Tool: "Read"}, {Tool: "Bash", Duration: &analysisWingClient.Duration{P50Ms: 5}}}}, c.err
}

type fakeIntelligenceWing struct {
	intelligenceWingClient.IntelligenceWingClient
	err error
}

func (c *fakeIntelligenceWing) GetPredictions(_ context.Context, request intelligenceWingClient.GetPredictionsRequest) (intelligenceWingClient.GetPredictionsResponse, error) {
	return intelligenceWingClient.GetPredictionsResponse{Remarks: "for " + request.ProjectID, Data: intelligenceWingClient.PredictionData{CurrentStatus: map[string]interface{}{"habits": map[string]interface{}{"state": "ready"}, "odd": 5}}}, c.err
}

func TestGatewayPassesEverythingOn(t *testing.T) {
	s := newTestServer(t)
	analysis, intelligence := &fakeAnalysisWing{}, &fakeIntelligenceWing{}
	inner := s.Service.(*service)
	for _, client := range []interface{ Close() error }{inner.analysisWingClient, inner.intelligenceWingClient} {
		_ = client.Close()
	}
	realAnalysis, realIntelligence := inner.analysisWingClient, inner.intelligenceWingClient
	inner.analysisWingClient, inner.intelligenceWingClient = analysis, intelligence
	defer func() { inner.analysisWingClient, inner.intelligenceWingClient = realAnalysis, realIntelligence }()

	predictions, err := s.GetPredictions(t.Context(), dto.GetPredictionsRequest{ProjectID: " p "})
	if err != nil || predictions.Remarks != "for p" || len(predictions.CurrentStatus) != 2 {
		t.Errorf("got %+v and %v", predictions, err)
	}
	intelligence.err = fmt.Errorf("not running")
	if _, err := s.GetPredictions(t.Context(), dto.GetPredictionsRequest{ProjectID: "p"}); err == nil {
		t.Error("predictions need intelligenceWing")
	}
	if _, err := s.GetPredictions(t.Context(), dto.GetPredictionsRequest{ProjectID: " "}); err == nil {
		t.Error("predictions need a project")
	}

	search, err := s.SearchAnalysisCalls(t.Context(), dto.SearchAnalysisCallsRequest{Filter: dto.AnalysisCallFilter{Tool: "Read", MinTimeMs: new(uint64(4))}, Order: enums.SlowestFirst, Limit: 3})
	if err != nil || search.Total != 9 || search.Calls[0].EventID != "e" || analysis.search.Filter.Tool != "Read" || *analysis.search.Filter.MinTimeMs != 4 || analysis.search.Order != "SLOWEST" || analysis.search.Limit != 3 {
		t.Errorf("got %+v and %v", search, err)
	}
	funnel, err := s.ComputeAnalysisFunnel(t.Context(), dto.ComputeAnalysisFunnelRequest{Steps: []dto.AnalysisFunnelStep{{Tool: "a"}, {Tool: "b", Result: enums.FailedResult}}, Scope: enums.SessionScope})
	if err != nil || funnel.Steps[0].StoppedExamples[0].SessionID != "s" || analysis.funnel.Steps[1].Result != "FAILED" || analysis.funnel.Scope != "SESSION" || funnel.FinishedExamples == nil {
		t.Errorf("got %+v and %v", funnel, err)
	}
	tools, err := s.GetAnalysisTools(t.Context(), dto.GetAnalysisToolsRequest{})
	if err != nil || tools.Tools[0].Duration != nil || tools.Tools[1].Duration.P50Ms != 5 {
		t.Errorf("got %+v and %v", tools, err)
	}
}

func TestLatestEventsAndProjects(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"s":{"project_name":"shop"}}`)
	first, second := s.call("s", "one", ""), s.call("other", "two", "")
	if _, err := s.SessionEndHook(t.Context(), dto.SessionEndHookRequest{SessionID: "s"}); err != nil {
		t.Fatal(err)
	}
	all, err := s.GetLatestEvents(t.Context(), dto.GetLatestEventsRequest{})
	if err != nil || len(all.Events) != 2 || all.Events[0].EventID != second || all.Events[1].EventID != first {
		t.Fatalf("got %+v and %v", all.Events, err)
	}
	unscored, err := s.GetLatestEvents(t.Context(), dto.GetLatestEventsRequest{OnlyUnscored: true})
	if err != nil || len(unscored.Events) != 1 || unscored.Events[0].EventID != second || unscored.Events[0].ProjectID != nil {
		t.Errorf("got %+v and %v", unscored.Events, err)
	}
	projects, err := s.GetProjects(t.Context(), dto.GetProjectsRequest{})
	if err != nil || len(projects.Projects) != 1 || projects.Projects[0].Name != "shop" {
		t.Errorf("got %+v and %v", projects, err)
	}
	if inProject, err := s.GetLatestEvents(t.Context(), dto.GetLatestEventsRequest{ProjectID: projects.Projects[0].ID}); err != nil || len(inProject.Events) != 1 {
		t.Errorf("got %+v and %v", inProject, err)
	}
	if _, err := s.GetLatestEvents(t.Context(), dto.GetLatestEventsRequest{Limit: 101}); err == nil {
		t.Error("the limit must be checked")
	}
}
