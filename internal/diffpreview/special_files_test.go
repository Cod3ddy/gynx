package diffpreview

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const previewDeadline = 3 * time.Second

func buildWithinDeadline(t *testing.T, args []string) Result {
	t.Helper()

	results := make(chan Result, 1)
	go func() { results <- Build("cp", args) }()

	select {
	case result := <-results:
		return result
	case <-time.After(previewDeadline):
		require.FailNow(t, "preview did not finish in time")
		return Result{}
	}
}

func createPipeWithContent(t *testing.T, content string) (string, *os.File) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "pipe")
	require.NoError(t, syscall.Mkfifo(path, 0o600))

	pipe, err := os.OpenFile(path, os.O_RDWR, 0)
	require.NoError(t, err)
	t.Cleanup(func() { _ = pipe.Close() })

	_, err = pipe.WriteString(content)
	require.NoError(t, err)

	return path, pipe
}

func numberedLines(count, step int) []byte {
	var content strings.Builder
	for i := range count {
		fmt.Fprintf(&content, "%d\n", i*step)
	}
	return []byte(content.String())
}

func TestBuild_PipeIsNeverRead(t *testing.T) {
	testCases := []struct {
		name         string
		pipeIsSource bool
	}{
		{name: "pipe as source", pipeIsSource: true},
		{name: "pipe as destination", pipeIsSource: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pipePath, pipe := createPipeWithContent(t, "important\n")
			filePath := writeFile(t, t.TempDir(), "file.txt", []byte("old\n"))

			args := []string{filePath, pipePath}
			if tc.pipeIsSource {
				args = []string{pipePath, filePath}
			}

			result := buildWithinDeadline(t, args)
			assert.False(t, result.Applicable)

			unread := make([]byte, len("important\n"))
			_, err := pipe.Read(unread)
			require.NoError(t, err)
			assert.Equal(t, "important\n", string(unread))
		})
	}
}

func TestBuild_DeviceIsNotPreviewed(t *testing.T) {
	filePath := writeFile(t, t.TempDir(), "file.txt", []byte("old\n"))

	testCases := []struct {
		name string
		args []string
	}{
		{name: "device as source", args: []string{os.DevNull, filePath}},
		{name: "device as destination", args: []string{filePath, os.DevNull}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.False(t, buildWithinDeadline(t, tc.args).Applicable)
		})
	}
}

func TestBuild_SymlinkToRegularFileIsPreviewed(t *testing.T) {
	dir := t.TempDir()
	target := writeFile(t, dir, "target.txt", []byte("new\n"))
	dest := writeFile(t, dir, "dest.txt", []byte("old\n"))
	link := filepath.Join(dir, "link.txt")
	require.NoError(t, os.Symlink(target, link))

	result := Build("cp", []string{link, dest})

	require.True(t, result.Applicable)
	assert.Contains(t, result.Text, "-old")
	assert.Contains(t, result.Text, "+new")
}

func TestBuild_ManyLines(t *testing.T) {
	testCases := []struct {
		name        string
		src         []byte
		dest        []byte
		wantText    string
		notWantText string
	}{
		{
			name:        "at the limit shows the diff",
			src:         numberedLines(5000, 7),
			dest:        numberedLines(5000, 3),
			wantText:    "@@",
			notWantText: "too large",
		},
		{
			name:        "source over the limit",
			src:         numberedLines(5001, 7),
			dest:        []byte("old\n"),
			wantText:    "too large",
			notWantText: "@@",
		},
		{
			name:        "destination over the limit",
			src:         []byte("new\n"),
			dest:        numberedLines(5001, 3),
			wantText:    "too large",
			notWantText: "@@",
		},
		{
			name:        "both far over the limit",
			src:         numberedLines(60000, 7),
			dest:        numberedLines(60000, 3),
			wantText:    "too large",
			notWantText: "@@",
		},
		{
			name:        "identical files over the limit",
			src:         numberedLines(60000, 7),
			dest:        numberedLines(60000, 7),
			wantText:    "no differences",
			notWantText: "too large",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := writeFile(t, dir, "src.txt", tc.src)
			dest := writeFile(t, dir, "dest.txt", tc.dest)

			result := buildWithinDeadline(t, []string{src, dest})

			require.True(t, result.Applicable)
			assert.Contains(t, result.Text, tc.wantText)
			assert.NotContains(t, result.Text, tc.notWantText)
		})
	}
}
