package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	intelligenceWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/intelligenceWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/handler"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/router"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/service"
	staticCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/static_ctx"
	"go.uber.org/fx"
)

type App interface {
	Start() error
	Stop() error
}

type app struct {
	fxApp        *fx.App
	shutdowner   fx.Shutdowner
	serverResult chan error
}

func NewApp() (App, error) {
	a := &app{serverResult: make(chan error, 1)}
	a.fxApp = fx.New(
		fx.NopLogger,
		fx.Provide(func() (repository.Repository, error) {
			userHomeDirectory, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("find home directory: %w", err)
			}
			repoPath := filepath.Join(userHomeDirectory, "agenticIntelligence", "repository", "data.db")
			if err := os.MkdirAll(filepath.Dir(repoPath), 0o700); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
			return repository.NewRepository(repoPath)
		}),
		fx.Provide(staticCtx.NewContext),
		fx.Provide(apiCtx.NewContext),
		fx.Provide(analysisWingClient.NewAnalysisWingClient),
		fx.Provide(intelligenceWingClient.NewIntelligenceWingClient),
		fx.Provide(service.NewService),
		fx.Provide(handler.NewHandler),
		fx.Provide(router.NewRouter),
		fx.Populate(&a.shutdowner),
		fx.Invoke(func(lifecycle fx.Lifecycle, router router.Router, service service.Service) {
			lifecycle.Append(fx.Hook{
				OnStart: func(context.Context) error {
					go func() { a.serverResult <- router.ListenAndServe() }()
					return nil
				},
				OnStop: func(context.Context) error {
					return errors.Join(router.Close(), service.Close())
				},
			})
		}),
	)
	if err := a.fxApp.Err(); err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}
	return a, nil
}

func (a *app) Start() error {
	startCtx, cancelStart := context.WithTimeout(context.Background(), a.fxApp.StartTimeout())
	defer cancelStart()
	if err := a.fxApp.Start(startCtx); err != nil {
		return fmt.Errorf("start app: %w", err)
	}

	var serverErr error
	select {
	case <-a.fxApp.Wait():
	case serverErr = <-a.serverResult:
	}

	stopCtx, cancelStop := context.WithTimeout(context.Background(), a.fxApp.StopTimeout())
	defer cancelStop()
	if err := a.fxApp.Stop(stopCtx); err != nil {
		return errors.Join(serverErr, fmt.Errorf("stop app: %w", err))
	}
	return serverErr
}

func (a *app) Stop() error {
	if err := a.shutdowner.Shutdown(); err != nil {
		return fmt.Errorf("stop app: %w", err)
	}
	return nil
}
