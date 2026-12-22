package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("words_address: example:1234\n"), 0600))
	t.Setenv("WORDS_ADDRESS", "override:5678")
	for _, path := range []string{path, ""} {
		cfg, err := MustLoad(path)
		require.NoError(t, err)
		require.Equal(t, "override:5678", cfg.Address)
	}
}
