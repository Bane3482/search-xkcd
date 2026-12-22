package initor

import (
	"context"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/search/core"
)

type index struct{ builds, drops atomic.Int32 }

func (i *index) RebuildIndex(context.Context) error { i.builds.Add(1); return nil }
func (i *index) DropIndex(context.Context) error    { i.drops.Add(1); return nil }

type subscription struct {
	onEvent func(core.EventType)
	closed  bool
}

func (s *subscription) Subscribe(_ string, f func(core.EventType)) (core.Subscription, error) {
	s.onEvent = f
	return s, nil
}

func (s *subscription) Unsubscribe() error { s.closed = true; return nil }
func TestIndexLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		idx := new(index)
		sub := new(subscription)
		wg, err := New(idx, sub, slog.Default()).Init(ctx, time.Hour)
		require.NoError(t, err)
		require.EqualValues(t, 1, idx.builds.Load())
		sub.onEvent(core.EventTypeDrop)
		sub.onEvent(core.EventTypeUpdate)
		require.EqualValues(t, 1, idx.drops.Load())
		require.EqualValues(t, 2, idx.builds.Load())
		synctest.Wait()
		time.Sleep(time.Hour)
		synctest.Wait()
		cancel()
		wg.Wait()
		require.EqualValues(t, 3, idx.builds.Load())
		require.True(t, sub.closed)
	})
}
