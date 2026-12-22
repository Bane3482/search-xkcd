package grpc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "yadro.com/course/proto/update"
	"yadro.com/course/update/core"
)

type updater struct{ err error }

func (u updater) Update(context.Context) error { return u.err }
func (u updater) Drop(context.Context) error   { return u.err }
func (u updater) Stats(context.Context) (core.ServiceStats, error) {
	return core.ServiceStats{ComicsTotal: 9}, u.err
}

func (u updater) Status(context.Context) core.ServiceStatus { return core.StatusRunning }
func TestUpdateRPC(t *testing.T) {
	s := NewServer(updater{})
	got, err := s.Status(t.Context(), nil)
	require.NoError(t, err)
	require.Equal(t, pb.Status_STATUS_RUNNING, got.Status)
	stats, err := s.Stats(t.Context(), nil)
	require.NoError(t, err)
	require.EqualValues(t, 9, stats.ComicsTotal)
	_, err = s.Update(t.Context(), nil)
	require.NoError(t, err)
	_, err = s.Drop(t.Context(), nil)
	require.NoError(t, err)
	s = NewServer(updater{core.ErrAlreadyExists})
	_, err = s.Update(t.Context(), nil)
	require.Equal(t, codes.AlreadyExists, status.Code(err))
}
