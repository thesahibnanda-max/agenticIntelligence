package service

import (
	"context"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/api_ctx"
	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/normalization"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/validator"
)

type Service interface {
	GetConfig(ctx context.Context, request dto.GetConfigRequest) (dto.GetConfigResponse, error)
	GetFunnels(ctx context.Context, request dto.GetFunnelsRequest) (dto.GetFunnelsResponse, error)
	SaveFunnel(ctx context.Context, request dto.SaveFunnelRequest) (dto.SaveFunnelResponse, error)
	RemoveFunnel(ctx context.Context, request dto.RemoveFunnelRequest) (dto.RemoveFunnelResponse, error)
	Forward(ctx context.Context, request externalFacingServerClient.ForwardRequest) (externalFacingServerClient.ForwardResponse, error)
	Close() error
}

type service struct {
	apiCtx     apiCtx.Context
	repository repository.Repository
	client     externalFacingServerClient.ExternalFacingServerClient
}

func NewService(apiCtx apiCtx.Context, repository repository.Repository, client externalFacingServerClient.ExternalFacingServerClient) Service {
	return &service{apiCtx: apiCtx, repository: repository, client: client}
}

func (s *service) GetConfig(context.Context, dto.GetConfigRequest) (dto.GetConfigResponse, error) {
	return dto.GetConfigResponse{RefreshMs: s.apiCtx.RefreshMs(), Endpoints: s.apiCtx.Endpoints()}, nil
}

func (s *service) GetFunnels(ctx context.Context, _ dto.GetFunnelsRequest) (dto.GetFunnelsResponse, error) {
	funnels, err := s.repository.GetFunnels(ctx)
	if err != nil {
		return dto.GetFunnelsResponse{}, err
	}
	response := dto.GetFunnelsResponse{Funnels: make([]dto.Funnel, 0, len(funnels))}
	for _, funnel := range funnels {
		steps := make([]dto.FunnelStep, 0, len(funnel.Steps))
		for _, step := range funnel.Steps {
			steps = append(steps, dto.FunnelStep(step))
		}
		response.Funnels = append(response.Funnels, dto.Funnel{ID: funnel.ID, Name: funnel.Name, Scope: funnel.Scope, Steps: steps})
	}
	return response, nil
}

func (s *service) SaveFunnel(ctx context.Context, request dto.SaveFunnelRequest) (dto.SaveFunnelResponse, error) {
	request.Funnel.ID = normalization.Text(request.Funnel.ID)
	request.Funnel.Name = normalization.Text(request.Funnel.Name)
	if vErr := validator.ValidateSaveFunnelRequest(request); vErr != nil {
		return dto.SaveFunnelResponse{}, vErr
	}
	steps := make([]repository.FunnelStep, 0, len(request.Funnel.Steps))
	for _, step := range request.Funnel.Steps {
		steps = append(steps, repository.FunnelStep(step))
	}
	saved, err := s.repository.SaveFunnel(ctx, repository.Funnel{ID: request.Funnel.ID, Name: request.Funnel.Name, Scope: request.Funnel.Scope, Steps: steps})
	if err != nil {
		return dto.SaveFunnelResponse{}, err
	}
	request.Funnel.ID = saved.ID
	return dto.SaveFunnelResponse{Funnel: request.Funnel}, nil
}

func (s *service) RemoveFunnel(ctx context.Context, request dto.RemoveFunnelRequest) (dto.RemoveFunnelResponse, error) {
	request.ID = normalization.Text(request.ID)
	if vErr := validator.ValidateRemoveFunnelRequest(request); vErr != nil {
		return dto.RemoveFunnelResponse{}, vErr
	}
	removed, err := s.repository.RemoveFunnel(ctx, request.ID)
	return dto.RemoveFunnelResponse{Removed: removed}, err
}

func (s *service) Forward(ctx context.Context, request externalFacingServerClient.ForwardRequest) (externalFacingServerClient.ForwardResponse, error) {
	return s.client.Forward(ctx, request)
}

func (s *service) Close() error {
	return s.client.Close()
}
