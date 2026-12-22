package eventbus

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"

	"yadro.com/course/search/core"
)

type broker struct {
	subject  string
	handler  nats.MsgHandler
	flushed  bool
	err      error
	flushErr error
}

func (b *broker) Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error) {
	b.subject = subject
	b.handler = handler
	if b.err != nil {
		return nil, b.err
	}
	return &nats.Subscription{}, nil
}

func (b *broker) Flush() error { b.flushed = true; return b.flushErr }
func TestSubscribe(t *testing.T) {
	conn := new(broker)
	bus := NatsEventBus{log: slog.Default(), nc: conn}
	var got []core.EventType
	sub, err := bus.Subscribe("update", func(e core.EventType) { got = append(got, e) })
	require.NoError(t, err)
	require.Equal(t, "update", conn.subject)
	require.True(t, conn.flushed)
	require.NotNil(t, sub)
	for _, data := range []string{"EventUpdate", "EventDrop", "other"} {
		conn.handler(&nats.Msg{Subject: "update", Data: []byte(data)})
	}
	require.Equal(t, []core.EventType{core.EventTypeUpdate, core.EventTypeDrop, core.EventTypeUnknown}, got)
	conn.err = errors.New("subscribe failed")
	_, err = bus.Subscribe("update", nil)
	require.ErrorIs(t, err, conn.err)
}

func TestSubscribeRequiresFlush(t *testing.T) {
	failure := errors.New("flush failed")
	bus := NatsEventBus{log: slog.Default(), nc: &broker{flushErr: failure}}
	sub, err := bus.Subscribe("update", nil)
	require.ErrorIs(t, err, failure)
	require.Nil(t, sub)
}
