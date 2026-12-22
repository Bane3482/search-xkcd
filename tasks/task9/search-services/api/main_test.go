package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/api/config"
)

func TestGatewayRoutes(t *testing.T) {
	t.Setenv("ADMIN_USER", "admin")
	t.Setenv("ADMIN_PASSWORD", "test-pass")
	h, err := newHandler(config.Config{
		TokenTTL:          time.Minute,
		SearchConcurrency: 1,
		SearchRate:        10,
		WordsAddress:      "words:80",
		SearchAddress:     "search:80",
		UpdateAddress:     "update:80",
	}, mustMakeLogger("INFO"))
	require.NoError(t, err)
	for _, tc := range []struct {
		method, path string
		body         io.Reader
		code         int
	}{
		{"POST", "/api/login", bytes.NewBufferString(`{"name":"admin","password":"test-pass"}`), http.StatusOK},
		{"POST", "/api/db/update", nil, http.StatusUnauthorized},
		{"DELETE", "/api/db", nil, http.StatusUnauthorized},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, tc.body))
		require.Equal(t, tc.code, w.Code)
	}
	metrics := httptest.NewRecorder()
	h.ServeHTTP(metrics, httptest.NewRequest("GET", "/metrics", nil))
	require.Equal(t, http.StatusOK, metrics.Code)
	require.Contains(t, metrics.Body.String(), `http_request_duration_seconds_count{url="/api/login",status="200"}`)
	require.Contains(t, metrics.Body.String(), `http_request_duration_seconds_count{url="/api/db/update",status="401"}`)
}

func TestInvalidListenAddress(t *testing.T) {
	t.Setenv("ADMIN_USER", "admin")
	t.Setenv("ADMIN_PASSWORD", "test-pass")
	t.Setenv("API_ADDRESS", "invalid address")
	require.ErrorContains(t, run(""), "missing port")
}
