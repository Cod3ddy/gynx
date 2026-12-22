package diffpreview

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cod3ddy/gynx/internal/visibletext"
	"github.com/pmezard/go-difflib/difflib"
)

const (
	maxDiffBytes     = 512 * 1024 // per file read cap
	maxDiffLines     = 5000
	binarySniffBytes = 8000 // bytes scanned for a NUL byte, mirrors git's binary deetection heuristic
)

type Result struct {
	Applicable bool // true if there's something worth showing before the confirm prompt
	Text       string
}

// Build inspects a cp/mv invocation's arguments and, if the destination
// already exists as a regular file, returns a preview of what will happen to
// it. It never errors: any failure to stat/read a file degrades to a
// non-applicable Result, since this is advisory only and must never block or
// crash command execution.
func Build(command string, args []string) Result {
	if command != "cp" && command != "mv" {
		return Result{}
	}

	if changesDestination(args) {
		return Result{}
	}

	src, dest, ok := extractSrcDest(args)
	if !ok {
		return Result{}
	}

	destInfo, err := os.Stat(dest)
	if err == nil && destInfo.IsDir() {
		dest = filepath.Join(dest, filepath.Base(src))
		destInfo, err = os.Stat(dest)
	}
	if err != nil || !destInfo.Mode().IsRegular() {
		return Result{}
	}

	srcInfo, err := os.Stat(src)
	if err != nil || !srcInfo.Mode().IsRegular() {
		return Result{}
	}

	srcName, destName := visibletext.EscapeLine(src), visibletext.EscapeLine(dest)

	if destInfo.Size() > maxDiffBytes || srcInfo.Size() > maxDiffBytes {
		return tooLargeResult(srcName, destName)
	}

	destBytes, err := os.ReadFile(dest)
	if err != nil {
		return Result{}
	}
	srcBytes, err := os.ReadFile(src)
	if err != nil {
		return Result{}
	}

	if bytes.Equal(destBytes, srcBytes) {
		return Result{
			Applicable: true,
			Text:       fmt.Sprintf("no differences: %s already matches %s", destName, srcName),
		}
	}

	if isBinary(destBytes) || isBinary(srcBytes) {
		return Result{
			Applicable: true,
			Text:       fmt.Sprintf("this will overwrite %s with %s (binary file, no diff available)", destName, srcName),
		}
	}

	if countLines(destBytes) > maxDiffLines || countLines(srcBytes) > maxDiffLines {
		return tooLargeResult(srcName, destName)
	}

	diffText, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{
		A:        difflib.SplitLines(string(destBytes)),
		B:        difflib.SplitLines(string(srcBytes)),
		FromFile: destName,
		ToFile:   srcName,
		Context:  3,
	})
	if err != nil || diffText == "" {
		return Result{
			Applicable: true,
			Text:       fmt.Sprintf("no differences: %s already matches %s", destName, srcName),
		}
	}

	return Result{Applicable: true, Text: diffText}
}

func changesDestination(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}

		if arg == "--parents" || strings.HasPrefix(arg, "--target-directory") {
			return true
		}

		isShortFlagGroup := strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--")
		if isShortFlagGroup && strings.Contains(arg, "t") {
			return true
		}
	}
	return false
}

func tooLargeResult(src, dest string) Result {
	return Result{
		Applicable: true,
		Text:       fmt.Sprintf("%s will overwrite %s (file too large to preview)", src, dest),
	}
}

func countLines(content []byte) int {
	return bytes.Count(content, []byte("\n"))
}

// extractSrcDest pulls the final two positional (non-flag) arguments out of
// a cp/mv invocation.
//
// BUT: for now this this is not a real CLI argument parser. It
// assumes GNU-style boolean flags with no attached value (-r, -f, -v, -rf,
// --recursive, ...) and treats every other token as positional, honoring
// "--" as an explicit end-of-flags marker. It does NOT understand flags that
// consume the next token as a value (-t DIR, --target-directory DIR), or
// multiple sources into a directory (cp a b c dir/). Any of those shapes
// simply fail to produce exactly 2 positional args and Build returns a
// non-applicable Result — cp/mv still executes normally, it just doesn't get
// a preview. Upgrade path if this ever matters: a real flag table per
// command.
func extractSrcDest(args []string) (src, dest string, ok bool) {
	var positional []string
	flagsDone := false

	for _, arg := range args {
		if !flagsDone && arg == "--" {
			flagsDone = true
			continue
		}
		if !flagsDone && len(arg) > 1 && arg[0] == '-' {
			continue
		}
		positional = append(positional, arg)
	}

	if len(positional) != 2 {
		return "", "", false
	}

	return positional[0], positional[1], true
}

// isBinary reports whether data looks like binary content: a NUL byte
// anywhere in the first binarySniffBytes bytes, the same heuristic git uses apparently...
func isBinary(data []byte) bool {
	if len(data) > binarySniffBytes {
		data = data[:binarySniffBytes]
	}
	return bytes.IndexByte(data, 0) != -1
}
