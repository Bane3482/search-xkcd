package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

type verifier struct{}

func (verifier) Verify(token string) error {
	if token == "valid" {
		return nil
	}
	return errors.New("invalid")
}

func TestAuthWithMetrics(t *testing.T) {
	h := WithMetrics(Auth(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	}, verifier{}))
	for _, tc := range []struct {
		header string
		status int
	}{{"", 401}, {"Token bad", 401}, {"Token valid", 201}} {
		r := httptest.NewRequest("GET", "/admin", nil)
		r.Header.Set("Authorization", tc.header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		require.Equal(t, tc.status, w.Code)
	}
}

func TestConcurrencyLimit(t *testing.T) {
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	done := make(chan struct{})
	h := Concurrency(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		w.WriteHeader(http.StatusNoContent)
	}, 1)
	first := httptest.NewRecorder()
	go func() {
		defer close(done)
		h(first, httptest.NewRequest("GET", "/", nil))
	}()
	<-entered
	busy := httptest.NewRecorder()
	h(busy, httptest.NewRequest("GET", "/", nil))
	close(release)
	<-done
	require.Equal(t, 503, busy.Code)
	require.Equal(t, 204, first.Code)
	again := httptest.NewRecorder()
	h(again, httptest.NewRequest("GET", "/", nil))
	require.Equal(t, 204, again.Code)
}

func TestTokenBucketSpacing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		limiter := NewTokenBucketLimiter(ctx, 2, time.Second)
		start := time.Now()
		limiter.Allow(ctx)
		limiter.Allow(ctx)
		require.Equal(t, time.Second, time.Since(start))
	})
}
