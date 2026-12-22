package rest

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"yadro.com/course/api/core"
)

type backend struct {
	core.Updater
	core.Searcher
	limit int
}

func (*backend) Ping(context.Context) error { return nil }
func (*backend) Login(name, pass string) (string, error) {
	if name == "test" && pass == "secret" {
		return "ok-token", nil
	}
	return "", core.ErrNotFound
}

func (*backend) Update(context.Context) error { return core.ErrAlreadyExists }
func (*backend) Stats(context.Context) (core.UpdateStats, error) {
	return core.UpdateStats{ComicsFetched: 2}, nil
}

func (*backend) Status(context.Context) (core.UpdateStatus, error) {
	return core.StatusUpdateRunning, nil
}

func (*backend) Drop(context.Context) error { return nil }
func (b *backend) Search(_ context.Context, phrase string, limit int) ([]core.Comics, error) {
	b.limit = limit
	return []core.Comics{{ID: 7, URL: phrase}}, nil
}

func (b *backend) SearchIndex(ctx context.Context, phrase string, limit int) ([]core.Comics, error) {
	return b.Search(ctx, phrase, limit)
}

func TestHandlers(t *testing.T) {
	b := new(backend)
	log := slog.Default()
	for _, tc := range []struct {
		name       string
		h          http.HandlerFunc
		path, body string
		code       int
		contains   string
	}{
		{"login", NewLoginHandler(log, b), "/login", `{"name":"test","password":"secret"}`, 200, "ok-token"},
		{"bad json", NewLoginHandler(log, b), "/login", "{", 400, ""},
		{"bad login", NewLoginHandler(log, b), "/login", "{}", 401, ""},
		{"busy", NewUpdateHandler(log, b), "/update", "", 202, ""},
		{"stats", NewUpdateStatsHandler(log, b), "/stats", "", 200, `"comics_fetched": 2`},
		{"status", NewUpdateStatusHandler(log, b), "/status", "", 200, "running"},
		{"drop", NewDropHandler(log, b), "/drop", "", 200, ""},
		{"ping", NewPingHandler(log, map[string]core.Pinger{"words": b}), "/ping", "", 200, `"words": "ok"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.h(w, httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body)))
			require.Equal(t, tc.code, w.Code)
			require.Contains(t, w.Body.String(), tc.contains)
		})
	}
	for _, h := range []http.HandlerFunc{NewSearchHandler(log, b), NewSearchIndexHandler(log, b)} {
		for _, tc := range []struct {
			query         string
			status, limit int
		}{{"", 200, 10}, {"&limit=1", 200, 1}, {"&limit=-1", 400, 0}, {"&limit=text", 400, 0}} {
			w := httptest.NewRecorder()
			h(w, httptest.NewRequest("GET", "/?phrase=linux"+tc.query, nil))
			require.Equal(t, tc.status, w.Code)
			if tc.status == 200 {
				require.Equal(t, tc.limit, b.limit)
				require.JSONEq(t, `{"comics":[{"id":7,"url":"linux"}],"total":1}`, w.Body.String())
			}
		}
	}
}
