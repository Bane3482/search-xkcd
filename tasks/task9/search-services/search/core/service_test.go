package core

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

type keywords struct {
	words []string
	err   error
}

func (k keywords) Norm(context.Context, string) ([]string, error) { return k.words, k.err }

type catalog struct {
	t *testing.T
}

func (c catalog) Search(_ context.Context, words []string, limit int) ([]ComicsInfo, error) {
	require.Equal(c.t, []string{"linux"}, words)
	require.Equal(c.t, 1, limit)
	return []ComicsInfo{{ID: 1, URL: "scan-result"}}, nil
}

func (c catalog) SearchIndex(_ context.Context, words []string, limit int) ([]ComicsInfo, error) {
	require.Equal(c.t, []string{"linux"}, words)
	require.Equal(c.t, 1, limit)
	return []ComicsInfo{{ID: 2, URL: "index-result"}}, nil
}

func TestSearch(t *testing.T) {
	s, err := NewService(slog.Default(), catalog{t: t}, keywords{words: []string{"linux"}})
	require.NoError(t, err)
	scan, err := s.Search(t.Context(), "Linux", 1)
	require.NoError(t, err)
	require.Equal(t, []ComicsInfo{{ID: 1, URL: "scan-result"}}, scan)

	indexed, err := s.SearchIndex(t.Context(), "Linux", 1)
	require.NoError(t, err)
	require.Equal(t, []ComicsInfo{{ID: 2, URL: "index-result"}}, indexed)

	s.words = keywords{}
	got, err := s.Search(t.Context(), "the", 1)
	require.NoError(t, err)
	require.Empty(t, got)
	want := errors.New("normalizer unavailable")
	s.words = keywords{err: want}
	_, err = s.Search(t.Context(), "x", 1)
	require.ErrorIs(t, err, want)
}

func TestEventTypes(t *testing.T) {
	require.Equal(t, EventTypeUpdate, ToEventType(EventUpdate))
	require.Equal(t, EventTypeDrop, ToEventType(EventDrop))
	require.Equal(t, EventTypeUnknown, ToEventType("other"))
	comic := ToProtoComics([]ComicsInfo{{ID: 7, URL: "url"}})
	require.Len(t, comic, 1)
	require.EqualValues(t, 7, comic[0].Id)
	require.Equal(t, "url", comic[0].Url)
}
