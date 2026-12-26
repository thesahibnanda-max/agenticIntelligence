package service

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/validator"
)

type fakeClient struct {
	analysisWingClient.AnalysisWingClient
	projectID string
	err       error
	received  any
}

func (c *fakeClient) GetSessions(_ context.Context, request analysisWingClient.GetSessionsRequest) (analysisWingClient.GetSessionsResponse, error) {
	c.received = request
	return filled[analysisWingClient.GetSessionsResponse](c.projectID), c.err
}

func (c *fakeClient) GetSessionByID(_ context.Context, request analysisWingClient.GetSessionByIDRequest) (analysisWingClient.GetSessionByIDResponse, error) {
	c.received = request
	return filled[analysisWingClient.GetSessionByIDResponse](c.projectID), c.err
}

func (c *fakeClient) GetSessionFacts(_ context.Context, request analysisWingClient.GetSessionFactsRequest) (analysisWingClient.GetSessionFactsResponse, error) {
	c.received = request
	return filled[analysisWingClient.GetSessionFactsResponse](c.projectID), c.err
}

func (c *fakeClient) GetFindings(_ context.Context, request analysisWingClient.GetFindingsRequest) (analysisWingClient.GetFindingsResponse, error) {
	c.received = request
	return filled[analysisWingClient.GetFindingsResponse](c.projectID), c.err
}

func (c *fakeClient) DismissFinding(_ context.Context, request analysisWingClient.DismissFindingRequest) (analysisWingClient.DismissFindingResponse, error) {
	c.received = request
	return filled[analysisWingClient.DismissFindingResponse](c.projectID), c.err
}

func (c *fakeClient) GetModels(_ context.Context, request analysisWingClient.GetModelsRequest) (analysisWingClient.GetModelsResponse, error) {
	c.received = request
	return filled[analysisWingClient.GetModelsResponse](c.projectID), c.err
}

func (c *fakeClient) CompareModels(_ context.Context, request analysisWingClient.CompareModelsRequest) (analysisWingClient.CompareModelsResponse, error) {
	c.received = request
	return filled[analysisWingClient.CompareModelsResponse](c.projectID), c.err
}

func filled[T any](projectID string) T {
	var value T
	fill(reflect.ValueOf(&value).Elem(), "", projectID)
	return value
}

func fill(value reflect.Value, name string, projectID string) {
	switch value.Kind() {
	case reflect.Struct:
		for i := range value.NumField() {
			fill(value.Field(i), value.Type().Field(i).Name, projectID)
		}
	case reflect.Pointer:
		value.Set(reflect.New(value.Type().Elem()))
		fill(value.Elem(), name, projectID)
	case reflect.Slice:
		value.Set(reflect.MakeSlice(value.Type(), 1, 1))
		fill(value.Index(0), name, projectID)
	case reflect.String:
		if name == "ProjectID" || name == "ProjectIDs" {
			value.SetString(projectID)
		} else {
			value.SetString("value of " + name)
		}
	case reflect.Bool:
		value.SetBool(true)
	case reflect.Uint, reflect.Uint64:
		value.SetUint(uint64(len(name)))
	case reflect.Float64:
		value.SetFloat(float64(len(name)))
	}
}

func checkFilled(t *testing.T, value reflect.Value, path string) {
	t.Helper()
	switch value.Kind() {
	case reflect.Struct:
		for i := range value.NumField() {
			checkFilled(t, value.Field(i), path+"."+value.Type().Field(i).Name)
		}
	case reflect.Pointer:
		if value.IsNil() {
			t.Errorf("%s is empty", path)
			return
		}
		checkFilled(t, value.Elem(), path)
	case reflect.Slice:
		if value.Len() != 1 {
			t.Errorf("%s has %d items", path, value.Len())
			return
		}
		checkFilled(t, value.Index(0), path)
	default:
		name := path[len(path)-len(filepath.Ext(path))+1:]
		isWrongText := value.Kind() == reflect.String && len(value.String()) > 9 && value.String()[:9] == "value of " && value.String() != "value of "+name
		if value.IsZero() || isWrongText {
			t.Errorf("%s is wrong: %v", path, value)
		}
	}
}

func newAnalysisService(t *testing.T) (*service, *fakeClient) {
	t.Helper()
	database, err := repository.NewRepository(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	project, err := database.RegisterProject(t.Context(), repository.RegisterProjectParams{Name: "Billing", NormalizedName: "billing"})
	if err != nil {
		t.Fatal(err)
	}
	client := &fakeClient{projectID: project.ID}
	return &service{repository: database, analysisWingClient: client}, client
}

func TestAnalysisKeepsEveryField(t *testing.T) {
	t.Parallel()
	s, client := newAnalysisService(t)
	check := func(response any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		checkFilled(t, reflect.ValueOf(response), reflect.TypeOf(response).Name())
		checkFilled(t, reflect.ValueOf(client.received), reflect.TypeOf(client.received).Name())
	}
	check(s.GetAnalysisSessions(t.Context(), dto.GetAnalysisSessionsRequest{ProjectID: " " + client.projectID, Model: "m", Offset: 1, Limit: 2}))
	check(s.GetAnalysisSessionByID(t.Context(), dto.GetAnalysisSessionByIDRequest{SessionID: " s "}))
	check(s.GetAnalysisSessionFacts(t.Context(), dto.GetAnalysisSessionFactsRequest{SessionID: "s", Model: "m", Offset: 1, Limit: 2}))
	check(s.GetAnalysisFindings(t.Context(), dto.GetAnalysisFindingsRequest{SessionID: "s", ProjectID: client.projectID, Rule: "r", Model: "m", IncludeDismissed: true, Offset: 1, Limit: 2}))
	check(s.DismissAnalysisFinding(t.Context(), dto.DismissAnalysisFindingRequest{FindingID: "f"}))
	check(s.GetAnalysisModels(t.Context(), dto.GetAnalysisModelsRequest{ProjectID: client.projectID}))
	check(s.CompareAnalysisModels(t.Context(), dto.CompareAnalysisModelsRequest{ProjectID: client.projectID, FirstModel: "a", SecondModel: "b"}))

	sessions, err := s.GetAnalysisSessions(t.Context(), dto.GetAnalysisSessionsRequest{})
	if err != nil || sessions.Sessions[0].Projects[0].Name != "Billing" {
		t.Fatalf("got %+v %v", sessions, err)
	}
	client.projectID = "unknown"
	findings, err := s.GetAnalysisFindings(t.Context(), dto.GetAnalysisFindingsRequest{})
	if err != nil || findings.Findings[0].ProjectID != "unknown" || findings.Findings[0].ProjectName != "" {
		t.Fatalf("got %+v %v", findings, err)
	}
}

func TestAnalysisErrors(t *testing.T) {
	t.Parallel()
	s, client := newAnalysisService(t)
	call := func(_ any, err error) error { return err }
	for name, err := range map[string]error{
		"limit":           call(s.GetAnalysisSessions(t.Context(), dto.GetAnalysisSessionsRequest{Limit: 101})),
		"offset":          call(s.GetAnalysisFindings(t.Context(), dto.GetAnalysisFindingsRequest{Offset: 1 << 40})),
		"project id":      call(s.GetAnalysisSessions(t.Context(), dto.GetAnalysisSessionsRequest{ProjectID: "x"})),
		"session id":      call(s.GetAnalysisSessionByID(t.Context(), dto.GetAnalysisSessionByIDRequest{})),
		"facts":           call(s.GetAnalysisSessionFacts(t.Context(), dto.GetAnalysisSessionFactsRequest{SessionID: " "})),
		"models":          call(s.GetAnalysisModels(t.Context(), dto.GetAnalysisModelsRequest{ProjectID: "x"})),
		"compare project": call(s.CompareAnalysisModels(t.Context(), dto.CompareAnalysisModelsRequest{FirstModel: "a", SecondModel: "b"})),
		"compare model":   call(s.CompareAnalysisModels(t.Context(), dto.CompareAnalysisModelsRequest{ProjectID: client.projectID, FirstModel: "a"})),
		"finding id":      call(s.DismissAnalysisFinding(t.Context(), dto.DismissAnalysisFindingRequest{})),
	} {
		if !validator.IsValidationError(err) || client.received != nil {
			t.Errorf("%s: got %v", name, err)
		}
	}
	client.err = errors.New("analysisWing is off")
	for name, err := range map[string]error{
		"sessions": call(s.GetAnalysisSessions(t.Context(), dto.GetAnalysisSessionsRequest{})),
		"session":  call(s.GetAnalysisSessionByID(t.Context(), dto.GetAnalysisSessionByIDRequest{SessionID: "s"})),
		"facts":    call(s.GetAnalysisSessionFacts(t.Context(), dto.GetAnalysisSessionFactsRequest{SessionID: "s"})),
		"findings": call(s.GetAnalysisFindings(t.Context(), dto.GetAnalysisFindingsRequest{})),
		"models":   call(s.GetAnalysisModels(t.Context(), dto.GetAnalysisModelsRequest{})),
		"compare":  call(s.CompareAnalysisModels(t.Context(), dto.CompareAnalysisModelsRequest{ProjectID: client.projectID, FirstModel: "a", SecondModel: "b"})),
		"dismiss":  call(s.DismissAnalysisFinding(t.Context(), dto.DismissAnalysisFindingRequest{FindingID: "f"})),
	} {
		if !errors.Is(err, client.err) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
