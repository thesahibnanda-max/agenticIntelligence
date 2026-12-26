package consumer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	topic              = "agent_session_hook"
	batchSize          = 10
	pollInterval       = time.Second
	firstRetryDelay    = time.Second
	maxRetryDelay      = time.Minute
	connectionLifetime = time.Minute
)

type StartConsumerParams struct {
	LoadMessages  func(ctx context.Context, messages [][]byte) ([][]byte, error)
	HandleMessage func(ctx context.Context, message []byte) error
}

type Consumer interface {
	StartConsumer(ctx context.Context, params StartConsumerParams) error
	StopConsumer(ctx context.Context) error
}

type consumer struct {
	db       *sql.DB
	name     string
	running  chan struct{}
	stopCtx  context.Context
	stop     context.CancelFunc
	abortCtx context.Context
	abort    context.CancelFunc
	stopOnce sync.Once
	stopErr  error
}

func (c *consumer) StartConsumer(ctx context.Context, params StartConsumerParams) error {
	if c.stopCtx.Err() != nil {
		return fmt.Errorf("start consumer: already stopped")
	}
	select {
	case c.running <- struct{}{}:
		defer func() { <-c.running }()
	default:
		return fmt.Errorf("start consumer: already running")
	}

	loopCtx, cancelLoop := context.WithCancel(ctx)
	defer cancelLoop()
	defer context.AfterFunc(c.stopCtx, cancelLoop)()

	messageCtx, cancelMessage := context.WithCancel(ctx)
	defer cancelMessage()
	defer context.AfterFunc(c.abortCtx, cancelMessage)()

	for loopCtx.Err() == nil {
		var events []streamEvent
		if !c.retry(loopCtx, "read events", func() (err error) {
			events, err = c.readEvents()
			return err
		}) {
			return nil
		}

		messages := make([][]byte, 0, len(events))
		for _, event := range events {
			messages = append(messages, []byte(event.Payload))
		}
		if len(messages) > 0 && !c.retry(loopCtx, "load events", func() error {
			loaded, err := params.LoadMessages(messageCtx, messages)
			if err == nil && len(loaded) != len(messages) {
				err = fmt.Errorf("asked for %d events but got %d", len(messages), len(loaded))
			}
			if err == nil {
				messages = loaded
			}
			return err
		}) {
			return nil
		}

		for i, event := range events {
			if loopCtx.Err() != nil {
				return nil
			}
			if !c.retry(loopCtx, fmt.Sprintf("handle event at position %d", event.Offset), func() error {
				return c.handle(messageCtx, messages[i], params.HandleMessage)
			}) {
				return nil
			}
			if !c.retry(loopCtx, fmt.Sprintf("save position %d", event.Offset), func() error {
				return c.savePosition(event.Offset)
			}) {
				return nil
			}
		}

		if len(events) < batchSize && !c.wait(loopCtx, pollInterval) {
			return nil
		}
	}
	return nil
}

func (c *consumer) StopConsumer(ctx context.Context) error {
	c.stopOnce.Do(func() {
		c.stop()
		select {
		case c.running <- struct{}{}:
		case <-ctx.Done():
			c.stopErr = fmt.Errorf("stop consumer: current event did not finish: %w", ctx.Err())
		}
		c.abort()
		if err := c.db.Close(); err != nil {
			c.stopErr = errors.Join(c.stopErr, fmt.Errorf("close queue database: %w", err))
		}
	})
	return c.stopErr
}
