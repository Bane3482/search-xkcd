package eventbus

import (
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
	"yadro.com/course/search/core"
)

type connection interface {
	Subscribe(string, nats.MsgHandler) (*nats.Subscription, error)
	Flush() error
}

type NatsEventBus struct {
	log *slog.Logger
	nc  connection
}

func NewEventBus(address string, log *slog.Logger) (core.EventBus, error) {
	conn, err := nats.Connect(address)
	if err != nil {
		log.Error("create event bus", "error", err)
		return nil, err
	}

	return &NatsEventBus{
		log: log,
		nc:  conn,
	}, nil
}

func (e *NatsEventBus) Subscribe(subj string, visit func(core.EventType)) (core.Subscription, error) {
	var handler nats.MsgHandler = func(msg *nats.Msg) {
		event := core.Event(msg.Data)
		e.log.Info("eventbus got message", "subject", msg.Subject, "data", event)
		visit(core.ToEventType(event))
	}
	sub, err := e.nc.Subscribe(subj, handler)
	if err != nil {
		e.log.Error("nats event subscription", "subject", subj, "error", err)
		return nil, err
	}

	if err := e.nc.Flush(); err != nil {
		_ = sub.Unsubscribe()
		return nil, fmt.Errorf("nats eventbus flush subscription to %q: %w", subj, err)
	}

	return sub, nil
}
