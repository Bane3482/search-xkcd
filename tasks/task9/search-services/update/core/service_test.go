package core

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	pb "yadro.com/course/proto/update"
)

type catalog struct {
	ids   []int
	added []Comics
}

func (c *catalog) IDs(context.Context) ([]int, error) { return c.ids, nil }
func (c *catalog) Add(_ context.Context, v Comics) error {
	c.ids = append(c.ids, v.ID)
	c.added = append(c.added, v)
	return nil
}

func (c *catalog) Stats(context.Context) (DBStats, error) {
	return DBStats{ComicsFetched: len(c.ids)}, nil
}

func (c *catalog) Drop(context.Context) error { c.ids = nil; return nil }

type source struct{ failure error }

func (source) LastID(context.Context) (int, error) { return 3, nil }
func (s source) Get(_ context.Context, id int) (XKCDInfo, error) {
	if id == 3 && s.failure != nil {
		return XKCDInfo{}, s.failure
	}
	return XKCDInfo{ID: id, Title: "title", URL: "image"}, nil
}

type normalizer struct{}

func (normalizer) Norm(context.Context, string) ([]string, error) { return []string{"title"}, nil }

type events []Event

func (e *events) Publish(_ []byte, value []byte) error { *e = append(*e, Event(value)); return nil }

func TestIncrementalUpdate(t *testing.T) {
	db := &catalog{ids: []int{1}}
	var bus events
	missing := errors.New("upstream failure")
	s, err := NewService(slog.Default(), db, source{missing}, normalizer{}, &bus, 1)
	require.NoError(t, err)
	require.ErrorIs(t, s.Update(t.Context()), missing)
	require.Equal(t, []Comics{{ID: 2, URL: "image", Words: []string{"title"}}}, db.added)
	require.Equal(t, events{EventUpdate}, bus)
	s.xkcd = source{}
	require.NoError(t, s.Update(t.Context()))
	require.NoError(t, s.Update(t.Context()))
	require.Equal(t, events{EventUpdate, EventUpdate}, bus)
	require.Equal(t, StatusIdle, s.Status(t.Context()))
	stats, err := s.Stats(t.Context())
	require.NoError(t, err)
	require.Equal(t, 3, stats.ComicsFetched)
	require.Equal(t, 3, stats.ComicsTotal)
	require.NoError(t, s.Drop(t.Context()))
	require.Empty(t, db.ids)
	require.Equal(t, EventDrop, bus[len(bus)-1])
}

func TestProtoStatsAndStatus(t *testing.T) {
	require.Equal(t, pb.Status_STATUS_RUNNING, ToProtoStatus(StatusRunning))
	require.Equal(t, pb.Status_STATUS_IDLE, ToProtoStatus(StatusIdle))
	require.Equal(t, pb.Status_STATUS_UNSPECIFIED, ToProtoStatus("bad"))
	stats := ToProtoStats(ServiceStats{DBStats: DBStats{ComicsFetched: 3, WordsUnique: 2, WordsTotal: 7}, ComicsTotal: 4})
	require.EqualValues(t, 3, stats.ComicsFetched)
	require.EqualValues(t, 4, stats.ComicsTotal)
	require.EqualValues(t, 7, stats.WordsTotal)
	require.EqualValues(t, 2, stats.WordsUnique)
}

type blockedSource struct {
	source
	started chan struct{}
	resume  chan struct{}
}

func (s blockedSource) LastID(ctx context.Context) (int, error) {
	close(s.started)
	select {
	case <-s.resume:
		return 0, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func TestOverlappingUpdates(t *testing.T) {
	src := blockedSource{started: make(chan struct{}), resume: make(chan struct{})}
	var bus events
	service, err := NewService(slog.Default(), new(catalog), src, normalizer{}, &bus, 1)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- service.Update(ctx) }()
	<-src.started
	require.Equal(t, StatusRunning, service.Status(ctx))
	require.ErrorIs(t, service.Update(ctx), ErrAlreadyExists)

	close(src.resume)
	require.NoError(t, <-done)
	require.Equal(t, StatusIdle, service.Status(ctx))
	require.Empty(t, bus)
}
