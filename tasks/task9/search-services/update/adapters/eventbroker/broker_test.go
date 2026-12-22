package eventbroker

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

type publishFunc func(string, []byte) error

func (f publishFunc) Publish(s string, b []byte) error { return f(s, b) }
func TestPublish(t *testing.T) {
	want := errors.New("closed")
	for _, result := range []error{nil, want} {
		b := NatsBroker{log: slog.Default(), nc: publishFunc(func(s string, data []byte) error {
			require.Equal(t, "update", s)
			require.Equal(t, []byte("EventDrop"), data)
			return result
		})}
		require.ErrorIs(t, b.Publish([]byte("update"), []byte("EventDrop")), result)
	}
	_, err := NewBroker("nats://%invalid", slog.Default())
	require.Error(t, err)
}
