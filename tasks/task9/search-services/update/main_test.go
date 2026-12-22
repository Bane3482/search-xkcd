package main

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "yadro.com/course/proto/update"
	"yadro.com/course/update/config"
)

func TestServe(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	lis := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- serve(ctx, lis, nil, mustMakeLogger("DEBUG")) }()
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
	client := pb.NewUpdateClient(conn)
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

func TestNewUpdaterRejectsInvalidConfig(t *testing.T) {
	cfg := config.Config{WordsAddress: "words:8080", BrokerAddress: "nats://%invalid"}
	_, err := newUpdater(cfg, slog.Default(), nil)
	require.ErrorContains(t, err, "XKCD")
	cfg.XKCD.URL = "https://example.test"
	_, err = newUpdater(cfg, slog.Default(), nil)
	require.ErrorContains(t, err, "event broker")
}
