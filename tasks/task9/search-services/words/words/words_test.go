package words

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalize(t *testing.T) {
	n := New()
	require.Empty(t, n.Norm(""))
	require.ElementsMatch(t, []string{"follow", "question"}, n.Norm("followers, follower of the questions"))
}
