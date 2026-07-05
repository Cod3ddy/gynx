package diffpreview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, content, 0o644))
	return path
}

func TestBuild_NonCpMvCommand_NotApplicable(t *testing.T) {
	dir := t.TempDir()
	dest := writeFile(t, dir, "dest.txt", []byte("hello"))
	src := writeFile(t, dir, "src.txt", []byte("world"))

	result := Build("rm", []string{src, dest})
	assert.False(t, result.Applicable)
}

func TestBuild_DestMissing_NotApplicable(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", []byte("hello"))

	result := Build("cp", []string{src, filepath.Join(dir, "missing.txt")})
	assert.False(t, result.Applicable)
}

func TestBuild_DestIsDirectory_NotApplicable(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", []byte("hello"))
	destDir := filepath.Join(dir, "destdir")
	require.NoError(t, os.Mkdir(destDir, 0o755))

	result := Build("cp", []string{src, destDir})
	assert.False(t, result.Applicable)
}

func TestBuild_SrcMissing_NotApplicable(t *testing.T) {
	dir := t.TempDir()
	dest := writeFile(t, dir, "dest.txt", []byte("hello"))

	result := Build("cp", []string{filepath.Join(dir, "missing.txt"), dest})
	assert.False(t, result.Applicable)
}

func TestBuild_SrcIsDirectory_NotApplicable(t *testing.T) {
	dir := t.TempDir()
	dest := writeFile(t, dir, "dest.txt", []byte("hello"))
	srcDir := filepath.Join(dir, "srcdir")
	require.NoError(t, os.Mkdir(srcDir, 0o755))

	result := Build("cp", []string{srcDir, dest})
	assert.False(t, result.Applicable)
}

func TestBuild_FlagsBeforePositionals_Parses(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", []byte("new content\n"))
	dest := writeFile(t, dir, "dest.txt", []byte("old content\n"))

	result := Build("cp", []string{"-r", "-v", src, dest})
	assert.True(t, result.Applicable)
	assert.Contains(t, result.Text, "---")
	assert.Contains(t, result.Text, "+++")
}

func TestBuild_CombinedFlag_Parses(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", []byte("new\n"))
	dest := writeFile(t, dir, "dest.txt", []byte("old\n"))

	result := Build("cp", []string{"-rf", src, dest})
	assert.True(t, result.Applicable)
}

func TestBuild_DoubleDashSeparator_Parses(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", []byte("new\n"))
	dest := writeFile(t, dir, "dest.txt", []byte("old\n"))

	result := Build("cp", []string{"--", src, dest})
	assert.True(t, result.Applicable)
}

func TestBuild_FlagWithSeparateValue_NotApplicable(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", []byte("hello"))
	destDir := filepath.Join(dir, "destdir")
	require.NoError(t, os.Mkdir(destDir, 0o755))

	// extractSrcDest doesn't know -t takes a value, so it treats DIR as the
	// "source" -- which then fails the IsDir() source check in Build. This
	// documents the scope boundary: -t/--target-directory isn't understood
	// and yields no preview (for the "wrong" reason, but the right outcome).
	result := Build("cp", []string{"-t", destDir, src})
	assert.False(t, result.Applicable)
}

func TestBuild_MultipleSources_NotApplicable(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.txt", []byte("a"))
	b := writeFile(t, dir, "b.txt", []byte("b"))
	destDir := filepath.Join(dir, "destdir")
	require.NoError(t, os.Mkdir(destDir, 0o755))

	result := Build("cp", []string{a, b, destDir})
	assert.False(t, result.Applicable)
}

func TestBuild_IdenticalContent_NoDifferences(t *testing.T) {
	dir := t.TempDir()
	content := []byte("same bytes\n")
	src := writeFile(t, dir, "src.txt", content)
	dest := writeFile(t, dir, "dest.txt", content)

	result := Build("cp", []string{src, dest})
	require.True(t, result.Applicable)
	assert.Contains(t, result.Text, "no differences")
}

func TestBuild_DifferingTextContent_ProducesUnifiedDiff(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", []byte("line one\nline two\n"))
	dest := writeFile(t, dir, "dest.txt", []byte("line one\nold line two\n"))

	result := Build("mv", []string{src, dest})
	require.True(t, result.Applicable)
	assert.Contains(t, result.Text, "---")
	assert.Contains(t, result.Text, "+++")
	assert.Contains(t, result.Text, "@@")
}

func TestBuild_BinaryContent_NoDiffAvailable(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.bin", []byte{0x00, 0x01, 0x02})
	dest := writeFile(t, dir, "dest.bin", []byte("text content"))

	result := Build("cp", []string{src, dest})
	require.True(t, result.Applicable)
	assert.Contains(t, result.Text, "binary")
}

func TestBuild_OversizedFile_TooLargeNotice(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat("x", maxDiffBytes+1)
	src := writeFile(t, dir, "src.txt", []byte(big))
	dest := writeFile(t, dir, "dest.txt", []byte("small"))

	result := Build("cp", []string{src, dest})
	require.True(t, result.Applicable)
	assert.Contains(t, result.Text, "too large")
}
