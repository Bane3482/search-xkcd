package xkcd

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/update/core"
)

func TestComicInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/info.0.json":
			fmt.Fprint(w, `{"num":42}`)
		case "/7/info.0.json":
			fmt.Fprint(w, `{"num":7,"title":"Seven","img":"picture"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c, err := NewClient(server.URL, time.Second, slog.Default())
	require.NoError(t, err)
	id, err := c.LastID(t.Context())
	require.NoError(t, err)
	require.Equal(t, 42, id)
	comic, err := c.Get(t.Context(), 7)
	require.NoError(t, err)
	require.Equal(t, core.XKCDInfo{ID: 7, Title: "Seven", URL: "picture"}, comic)
	_, err = c.Get(t.Context(), 404)
	require.ErrorIs(t, err, core.ErrNotFound)
}
