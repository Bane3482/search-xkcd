package aaa

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/api/core"
)

func TestAdminLogin(t *testing.T) {
	t.Setenv("ADMIN_USER", "tester")
	t.Setenv("ADMIN_PASSWORD", "test-pass")
	auth, err := New(time.Minute, slog.Default())
	require.NoError(t, err)
	_, err = auth.Login("tester", "wrong")
	require.ErrorIs(t, err, core.ErrNotFound)
	token, err := auth.Login("tester", "test-pass")
	require.NoError(t, err)
	require.NoError(t, auth.Verify(token))
	require.Error(t, auth.Verify("invalid"))
}
