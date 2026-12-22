package grpc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "yadro.com/course/proto/search"
	"yadro.com/course/search/core"
)

type searcher struct{ indexed bool }

func (*searcher) Search(context.Context, string, int) ([]core.ComicsInfo, error) {
	return []core.ComicsInfo{{ID: 42, URL: "img"}}, nil
}

func (s *searcher) SearchIndex(ctx context.Context, q string, n int) ([]core.ComicsInfo, error) {
	s.indexed = true
	return s.Search(ctx, q, n)
}

func TestSearchEndpoints(t *testing.T) {
	backend := new(searcher)
	s := NewServer(backend)
	for index, fn := range []func(context.Context, *pb.SearchRequest) (*pb.SearchReply, error){s.Search, s.SearchIndex} {
		for _, req := range []*pb.SearchRequest{{Phrase: "x", Limit: -1}, {Limit: 1}} {
			_, err := fn(t.Context(), req)
			require.Equal(t, codes.InvalidArgument, status.Code(err))
		}
		got, err := fn(t.Context(), &pb.SearchRequest{Phrase: "x", Limit: 1})
		require.NoError(t, err)
		require.Equal(t, index == 1, backend.indexed)
		require.EqualValues(t, 1, got.Total)
		require.EqualValues(t, 42, got.Comics[0].Id)
		require.Equal(t, "img", got.Comics[0].Url)
	}
}
