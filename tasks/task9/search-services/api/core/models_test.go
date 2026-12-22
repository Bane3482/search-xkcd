package core

import (
	"testing"

	"github.com/stretchr/testify/require"

	s "yadro.com/course/proto/search"
	u "yadro.com/course/proto/update"
)

func TestFromProto(t *testing.T) {
	for input, want := range map[u.Status]UpdateStatus{u.Status_STATUS_IDLE: StatusUpdateIdle, u.Status_STATUS_RUNNING: StatusUpdateRunning, u.Status_STATUS_UNSPECIFIED: StatusUpdateUnknown} {
		require.Equal(t, want, FromProtoStatus(input))
	}
	require.Equal(t, []Comics{{ID: 8, URL: "url"}}, FromProtoComicsReply(&s.SearchReply{Comics: []*s.Comics{{Id: 8, Url: "url"}}}))
}
