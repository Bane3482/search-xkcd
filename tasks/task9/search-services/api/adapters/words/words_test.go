package words

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "yadro.com/course/proto/words"
)

type rpc struct {
	pingErr error
	phrase  string
}

func (r *rpc) Norm(_ context.Context, req *pb.WordsRequest, _ ...grpc.CallOption) (*pb.WordsReply, error) {
	r.phrase = req.Phrase
	return &pb.WordsReply{Words: []string{"follow"}}, nil
}

func TestNorm(t *testing.T) {
	c, err := NewClient("passthrough:///words", slog.Default())
	require.NoError(t, err)
	backend := new(rpc)
	c.client = backend
	got, err := c.Norm(t.Context(), "followers")
	require.NoError(t, err)
	require.Equal(t, "followers", backend.phrase)
	require.Equal(t, []string{"follow"}, got)
}

func (r *rpc) Ping(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, r.pingErr
}

func TestPingReturnsRPCError(t *testing.T) {
	backend := &rpc{pingErr: errors.New("unavailable")}
	c := Client{log: slog.Default(), client: backend}
	require.ErrorIs(t, c.Ping(t.Context()), backend.pingErr)
}
