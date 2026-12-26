package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/api_ctx"
	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/handler"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/router"
	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/service"
	"go.uber.org/fx"
)

const (
	analyseInterval   = time.Second
	maxAnalyseDelay   = time.Minute
	openQueueInterval = time.Second
	stopQueueTimeout  = 10 * time.Second
)

type App interface {
	Start() error
	Stop() error
}

type app struct {
	fxApp        *fx.App
	shutdowner   fx.Shutdowner
	service      service.Service
	queuePath    string
	consumerName string
	workers      sync.WaitGroup
	workerFailed chan error
}

func NewApp() (App, error) {
	userHomeDirectory, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	a := &app{
		queuePath:    filepath.Join(userHomeDirectory, "agenticIntelligence", "repository", "data.db"),
		workerFailed: make(chan error, 1),
	}
	workCtx, stopWork := context.WithCancel(context.Background())
	a.fxApp = fx.New(
		fx.NopLogger,
		fx.Provide(func() (repository.Repository, error) {
			return repository.NewRepository(filepath.Join(userHomeDirectory, "agenticIntelligence", "analysis", "analysis.db"))
		}),
		fx.Provide(apiCtx.NewContext),
		fx.Provide(externalFacingServerClient.NewExternalFacingServerClient),
		fx.Provide(service.NewService),
		fx.Provide(handler.NewHandler),
		fx.Provide(router.NewRouter),
		fx.Populate(&a.shutdowner, &a.service),
		fx.Invoke(func(lifecycle fx.Lifecycle, repository repository.Repository, router router.Router) {
			a.consumerName = repository.ConsumerName()
			lifecycle.Append(fx.Hook{
				OnStart: func(context.Context) error {
					if err := router.Listen(); err != nil {
						return errors.Join(err, a.service.Close())
					}
					a.startWorker(router.Serve)
					a.startWorker(func() error { return a.consumeEvents(workCtx) })
					a.startWorker(func() error { return a.analyseSessions(workCtx) })
					return nil
				},
				OnStop: func(context.Context) error {
					closeErr := router.Close()
					stopWork()
					a.workers.Wait()
					return errors.Join(closeErr, a.service.Close())
				},
			})
		}),
	)
	if err := a.fxApp.Err(); err != nil {
		stopWork()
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

	var workerErr error
	select {
	case <-a.fxApp.Wait():
	case workerErr = <-a.workerFailed:
	}

	stopCtx, cancelStop := context.WithTimeout(context.Background(), a.fxApp.StopTimeout())
	defer cancelStop()
	if err := a.fxApp.Stop(stopCtx); err != nil {
		return errors.Join(workerErr, fmt.Errorf("stop app: %w", err))
	}
	return workerErr
}

func (a *app) Stop() error {
	if err := a.shutdowner.Shutdown(); err != nil {
		return fmt.Errorf("stop app: %w", err)
	}
	return nil
}
