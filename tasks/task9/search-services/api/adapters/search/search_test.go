package search

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"yadro.com/course/api/core"
	pb "yadro.com/course/proto/search"
)

type rpc struct {
	pb.SearchClient
	err     error
	request *pb.SearchRequest
	indexed bool
}

func (r *rpc) Search(_ context.Context, req *pb.SearchRequest, _ ...grpc.CallOption) (*pb.SearchReply, error) {
	r.request = req
	return &pb.SearchReply{Comics: []*pb.Comics{{Id: 3, Url: "url"}}}, r.err
}

func (r *rpc) SearchIndex(ctx context.Context, req *pb.SearchRequest, opts ...grpc.CallOption) (*pb.SearchReply, error) {
	r.indexed = true
	return r.Search(ctx, req, opts...)
}

func TestSearchRPC(t *testing.T) {
	c, err := NewClient("passthrough:///search", slog.Default())
	require.NoError(t, err)
	backend := new(rpc)
	c.client = backend
	for index, fn := range []func(context.Context, string, int) ([]core.Comics, error){c.Search, c.SearchIndex} {
		got, err := fn(t.Context(), "linux", 2)
		require.NoError(t, err)
		require.Equal(t, index == 1, backend.indexed)
		require.Equal(t, "linux", backend.request.Phrase)
		require.EqualValues(t, 2, backend.request.Limit)
		require.Equal(t, []core.Comics{{ID: 3, URL: "url"}}, got)
	}
	backend.err = errors.New("upstream")
	_, err = c.SearchIndex(t.Context(), "linux", 2)
	require.ErrorIs(t, err, backend.err)
}
