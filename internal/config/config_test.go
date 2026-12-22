package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_TimeoutSeconds(t *testing.T) {
	testCases := []struct {
		name    string
		content string
		want    int
	}{
		{name: "missing file has no time limit", want: 0},
		{name: "file without the setting has no time limit", content: "non_interactive:\n  passthrough: false\n", want: 0},
		{name: "chosen time limit is kept", content: "timeout_seconds: 45\n", want: 45},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if tc.content != "" {
				require.NoError(t, os.WriteFile(path, []byte(tc.content), 0o644))
			}

			cfg, err := Load(path)
			require.NoError(t, err)

			assert.Equal(t, tc.want, cfg.TimeoutSeconds)
		})
	}
}
