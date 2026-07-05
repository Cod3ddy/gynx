package prompter

import (
	"errors"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func resetTUIHook(t *testing.T) {
	orig := runTUIConfirmFn
	t.Cleanup(func() { runTUIConfirmFn = orig })
}

func TestConfirm_TUISucceeds_ReturnsTUIResultWithoutTouchingStdin(t *testing.T) {
	resetTUIHook(t)
	runTUIConfirmFn = func(message string) (bool, error) {
		return true, nil
	}

	assert.True(t, Confirm("does this matter"))
}

func TestConfirm_TUIFails_FallsBackToLegacyPrompt(t *testing.T) {
	resetTUIHook(t)
	runTUIConfirmFn = func(message string) (bool, error) {
		return false, errors.New("tui unavailable")
	}

	origStdin := os.Stdin
	t.Cleanup(func() { os.Stdin = origStdin })

	inFile, err := os.CreateTemp("", "gynx-confirm-stdin-*")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Remove(inFile.Name()) })

	_, err = inFile.WriteString("y\n")
	require.NoError(t, err)
	_, err = inFile.Seek(0, io.SeekStart)
	require.NoError(t, err)
	os.Stdin = inFile

	assert.True(t, Confirm("legacy prompt fallback"))
}
