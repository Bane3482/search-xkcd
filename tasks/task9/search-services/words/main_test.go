package main

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "yadro.com/course/proto/words"
)

func TestServe(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	lis := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- serve(ctx, lis) }()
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
	client := pb.NewWordsClient(conn)
	_, err = client.Ping(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	reply, err := client.Norm(ctx, &pb.WordsRequest{Phrase: "followers"})
	require.NoError(t, err)
	require.Equal(t, []string{"follow"}, reply.Words)

	_, err = client.Norm(ctx, &pb.WordsRequest{Phrase: strings.Repeat("x", maxPhraseLen+1)})
	require.Equal(t, codes.ResourceExhausted, status.Code(err))
}

func TestInvalidListenAddress(t *testing.T) {
	t.Setenv("WORDS_ADDRESS", "invalid address")
	require.ErrorContains(t, run(""), "missing port")
}
