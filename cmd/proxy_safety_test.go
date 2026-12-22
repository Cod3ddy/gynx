package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func answerPrompt(t *testing.T, confirmed bool) *int {
	t.Helper()
	resetProxyHooks(t)

	promptCount := 0
	isInteractiveFn = func() bool { return true }
	confirmPromptFn = func(message string) bool {
		promptCount++
		return confirmed
	}
	return &promptCount
}

func writeProxyConfig(t *testing.T, content string) (configPath, watchlistPath string) {
	t.Helper()

	dir := t.TempDir()
	configPath = filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(configPath, []byte(content), 0o644))
	return configPath, filepath.Join(dir, "missing-watchlist.yaml")
}

func TestExecuteProxy_RecursiveDeleteAlwaysAsks(t *testing.T) {
	testCases := []struct {
		name  string
		flags []string
	}{
		{name: "rf", flags: []string{"-rf"}},
		{name: "fr", flags: []string{"-fr"}},
		{name: "capital Rf", flags: []string{"-Rf"}},
		{name: "long flags", flags: []string{"--recursive", "--force"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			promptCount := answerPrompt(t, false)
			configPath, watchlistPath := writeProxyConfig(t, "")

			dir := filepath.Join(t.TempDir(), "keep")
			require.NoError(t, os.Mkdir(dir, 0o755))

			args := append([]string{"rm"}, tc.flags...)
			err := executeProxy(configPath, watchlistPath, append(args, dir))

			require.EqualError(t, err, "aborted: command not executed")
			assert.Equal(t, 1, *promptCount)
			assert.DirExists(t, dir)
		})
	}
}
