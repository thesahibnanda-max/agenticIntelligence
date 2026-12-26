package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/api_ctx"
	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/handler"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/router"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/service"
	"github.com/thesahibnanda-max/agenticIntelligence/uiLayer/package/web"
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
			return repository.NewRepository(filepath.Join(userHomeDirectory, "agenticIntelligence", "ui", "funnels.json"))
		}),
		fx.Provide(apiCtx.NewContext),
		fx.Provide(web.NewWeb),
		fx.Provide(externalFacingServerClient.NewExternalFacingServerClient),
		fx.Provide(service.NewService),
		fx.Provide(handler.NewHandler),
		fx.Provide(router.NewRouter),
		fx.Populate(&a.shutdowner),
		fx.Invoke(func(lifecycle fx.Lifecycle, router router.Router, service service.Service, apiCtx apiCtx.Context) {
			lifecycle.Append(fx.Hook{
				OnStart: func(context.Context) error {
					if err := router.Listen(); err != nil {
						return errors.Join(err, service.Close())
					}
					log.Printf("open http://127.0.0.1:%d", apiCtx.Port())
					go func() { a.serverResult <- router.Serve() }()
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
