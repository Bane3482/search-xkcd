package eventbroker

import (
	"log/slog"

	"github.com/nats-io/nats.go"
	"yadro.com/course/update/core"
)

type publisher interface{ Publish(string, []byte) error }

type NatsBroker struct {
	log *slog.Logger
	nc  publisher
}

func NewBroker(address string, log *slog.Logger) (core.EventBroker, error) {
	conn, err := nats.Connect(address)
	if err != nil {
		log.Error("create new nats broker", "error", err)
		return nil, err
	}
	return &NatsBroker{
		log: log,
		nc:  conn,
	}, nil
}

func (b *NatsBroker) Publish(key []byte, value []byte) error {
	if err := b.nc.Publish(string(key), value); err != nil {
		b.log.Error("nats broker publish", "key", key, "value", value, "error", err)
		return err
	}
	return nil
}
