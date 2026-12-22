package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "yadro.com/course/proto/search"
	"yadro.com/course/search/adapters/initor"
	"yadro.com/course/search/core"
)

func TestServe(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	lis := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	indexer := initor.New(indexStorage{}, bus{}, slog.Default())
	go func() { done <- serve(ctx, lis, nil, indexer, time.Hour, mustMakeLogger("DEBUG")) }()
	defer func() {
		cancel()
		require.NoError(t, <-done)
	}()
	conn, err := grpc.NewClient("passthrough:///test",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
	)
	require.NoError(t, err)
	defer conn.Close()
	client := pb.NewSearchClient(conn)
	_, err = client.Ping(ctx, &emptypb.Empty{})
	require.NoError(t, err)
}

func TestLogLevels(t *testing.T) {
	for name, level := range map[string]slog.Level{"DEBUG": slog.LevelDebug, "INFO": slog.LevelInfo, "ERROR": slog.LevelError} {
		logger := mustMakeLogger(name)
		require.True(t, logger.Enabled(t.Context(), level))
		require.False(t, logger.Enabled(t.Context(), level-1))
	}
	require.Panics(t, func() { mustMakeLogger("invalid") })
}

func TestInvalidDatabaseConfig(t *testing.T) {
	t.Setenv("DB_ADDRESS", "postgres://%invalid")
	err := run("")
	require.ErrorContains(t, err, "db")
}

type indexStorage struct{}

func (indexStorage) RebuildIndex(context.Context) error { return nil }
func (indexStorage) DropIndex(context.Context) error    { return nil }

type bus struct{ err error }

func (b bus) Subscribe(string, func(core.EventType)) (core.Subscription, error) { return b, b.err }
func (bus) Unsubscribe() error                                                  { return nil }

func TestServeRejectsFailedSubscription(t *testing.T) {
	failure := errors.New("subscription failed")
	indexer := initor.New(indexStorage{}, bus{err: failure}, slog.Default())
	lis := bufconn.Listen(1 << 20)
	defer lis.Close()
	require.ErrorIs(t, serve(t.Context(), lis, nil, indexer, time.Hour, slog.Default()), failure)
}
