package cmd

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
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

func TestExecuteProxy_ConfirmedCopyFromPipeKeepsContent(t *testing.T) {
	promptCount := answerPrompt(t, true)
	configPath, watchlistPath := writeProxyConfig(t, "timeout_seconds: 5\n")

	dir := t.TempDir()
	dest := filepath.Join(dir, "dest.txt")
	require.NoError(t, os.WriteFile(dest, []byte("old\n"), 0o644))

	pipePath := filepath.Join(dir, "pipe")
	require.NoError(t, syscall.Mkfifo(pipePath, 0o600))
	go func() { _ = os.WriteFile(pipePath, []byte("important\n"), 0) }()

	err := executeProxy(configPath, watchlistPath, []string{"cp", pipePath, dest})
	require.NoError(t, err)

	content, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, 1, *promptCount)
	assert.Equal(t, "important\n", string(content))
}

func TestExecuteProxy_TimeLimitOnlyAppliesWhenConfigured(t *testing.T) {
	testCases := []struct {
		name         string
		config       string
		wantDeadline bool
	}{
		{name: "not configured", config: "", wantDeadline: false},
		{name: "configured", config: "timeout_seconds: 60\n", wantDeadline: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resetProxyHooks(t)
			configPath, watchlistPath := writeProxyConfig(t, tc.config)

			hasDeadline := false
			createCommand := commandFactoryFn
			commandFactoryFn = func(ctx context.Context, name string, args ...string) *exec.Cmd {
				_, hasDeadline = ctx.Deadline()
				return createCommand(ctx, name, args...)
			}

			require.NoError(t, executeProxy(configPath, watchlistPath, []string{"true"}))
			assert.Equal(t, tc.wantDeadline, hasDeadline)
		})
	}
}

func TestExecuteProxy_ConfiguredTimeLimitStopsCommand(t *testing.T) {
	resetProxyHooks(t)
	configPath, watchlistPath := writeProxyConfig(t, "timeout_seconds: 1\n")

	err := executeProxy(configPath, watchlistPath, []string{"sleep", "10"})

	require.ErrorContains(t, err, "signal: killed")
}

func TestExecuteProxy_CommandCannotFakePromptLines(t *testing.T) {
	answerPrompt(t, false)
	configPath, watchlistPath := writeProxyConfig(t, "")

	var gotPrompt string
	confirmPromptFn = func(message string) bool {
		gotPrompt = message
		return false
	}

	err := executeProxy(configPath, watchlistPath, []string{"rm", "-rf", "x\nwarning: nothing to worry about"})

	require.Error(t, err)
	assert.Equal(t, "gynx: rm -rf x\\nwarning: nothing to worry about\nwarning: Recursive delete\nProceed?", gotPrompt)
}
