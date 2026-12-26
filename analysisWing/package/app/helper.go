package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/analysisWing/package/consumer"
)

func (a *app) startWorker(work func() error) {
	a.workers.Go(func() {
		if err := work(); err != nil {
			select {
			case a.workerFailed <- err:
			default:
				log.Printf("app: %v", err)
			}
		}
	})
}

func (a *app) consumeEvents(ctx context.Context) error {
	queue := a.openQueue(ctx)
	if queue == nil {
		return nil
	}

	finished := make(chan error, 1)
	go func() {
		finished <- queue.StartConsumer(context.WithoutCancel(ctx), consumer.StartConsumerParams{LoadMessages: a.service.LoadEvents, HandleMessage: a.service.HandleEvent})
	}()
	var consumeErr error
	select {
	case consumeErr = <-finished:
	case <-ctx.Done():
	}

	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopQueueTimeout)
	defer cancel()
	return errors.Join(consumeErr, queue.StopConsumer(stopCtx))
}

func (a *app) openQueue(ctx context.Context) consumer.Consumer {
	lastProblem := ""
	for {
		queue, err := consumer.NewConsumer(a.queuePath, a.consumerName)
		if err == nil {
			return queue
		}
		if err.Error() != lastProblem {
			lastProblem = err.Error()
			log.Printf("app: waiting for externalFacingServer's events: %v", err)
		}
		if !a.wait(ctx, openQueueInterval) {
			return nil
		}
	}
}

func (a *app) analyseSessions(ctx context.Context) error {
	delay := analyseInterval
	for a.wait(ctx, delay) {
		if err := a.analysePending(ctx); err != nil && ctx.Err() == nil {
			delay = min(delay*2, maxAnalyseDelay)
			log.Printf("app: trying again in %s: %v", delay, err)
			continue
		}
		delay = analyseInterval
	}
	return nil
}

func (a *app) analysePending(ctx context.Context) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic: %v\n%s", recovered, debug.Stack())
		}
	}()
	return a.service.AnalysePending(ctx)
}

func (a *app) wait(ctx context.Context, duration time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(duration):
		return true
	}
}
