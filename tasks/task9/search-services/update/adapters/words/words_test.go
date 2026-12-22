package words

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	pb "yadro.com/course/proto/words"
)

type rpc struct {
	pb.WordsClient
	phrase string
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
