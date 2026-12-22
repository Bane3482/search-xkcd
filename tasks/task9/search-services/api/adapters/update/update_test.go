package update

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/api/core"
	pb "yadro.com/course/proto/update"
)

type rpc struct {
	pb.UpdateClient
	dropped bool
}

func (r *rpc) Update(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return nil, status.Error(codes.AlreadyExists, "busy")
}

func (r *rpc) Drop(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	r.dropped = true
	return &emptypb.Empty{}, nil
}

func (r *rpc) Stats(context.Context, *emptypb.Empty, ...grpc.CallOption) (*pb.StatsReply, error) {
	return &pb.StatsReply{WordsTotal: 7, WordsUnique: 3, ComicsFetched: 2, ComicsTotal: 4}, nil
}

func (r *rpc) Status(context.Context, *emptypb.Empty, ...grpc.CallOption) (*pb.StatusReply, error) {
	return &pb.StatusReply{Status: pb.Status_STATUS_IDLE}, nil
}

func TestUpdateClient(t *testing.T) {
	c, err := NewClient("passthrough:///update", slog.Default())
	require.NoError(t, err)
	backend := new(rpc)
	c.client = backend
	state, err := c.Status(t.Context())
	require.NoError(t, err)
	require.Equal(t, core.StatusUpdateIdle, state)
	stats, err := c.Stats(t.Context())
	require.NoError(t, err)
	require.Equal(t, core.UpdateStats{WordsTotal: 7, WordsUnique: 3, ComicsFetched: 2, ComicsTotal: 4}, stats)
	require.ErrorIs(t, c.Update(t.Context()), core.ErrAlreadyExists)
	require.NoError(t, c.Drop(t.Context()))
	require.True(t, backend.dropped)
}
