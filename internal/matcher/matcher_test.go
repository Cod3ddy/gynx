package matcher

import (
	"testing"

	"github.com/cod3ddy/gynx/internal/watchlist"
	"github.com/stretchr/testify/assert"
)

func TestMatchRule_DefaultRmRule(t *testing.T) {
	testCases := []struct {
		name string
		args []string
		want bool
	}{
		{name: "recursive then force", args: []string{"-rf", "dir"}, want: true},
		{name: "force then recursive", args: []string{"-fr", "dir"}, want: true},
		{name: "capital recursive with force", args: []string{"-Rf", "dir"}, want: true},
		{name: "force with capital recursive", args: []string{"-fR", "dir"}, want: true},
		{name: "recursive only", args: []string{"-r", "dir"}, want: true},
		{name: "capital recursive only", args: []string{"-R", "dir"}, want: true},
		{name: "force only", args: []string{"-f", "file"}, want: true},
		{name: "separate flags", args: []string{"-r", "-f", "dir"}, want: true},
		{name: "combined with verbose", args: []string{"-vrf", "dir"}, want: true},
		{name: "recursive combined with verbose only", args: []string{"-vr", "dir"}, want: true},
		{name: "long recursive", args: []string{"--recursive", "dir"}, want: true},
		{name: "long force", args: []string{"--force", "file"}, want: true},
		{name: "flags after the path", args: []string{"dir", "-fr"}, want: true},
		{name: "plain delete", args: []string{"file"}, want: false},
		{name: "two plain files", args: []string{"first", "second"}, want: false},
		{name: "verbose only", args: []string{"-v", "file"}, want: false},
		{name: "interactive only", args: []string{"-i", "file"}, want: false},
		{name: "unrelated long flag containing the same letters", args: []string{"--preserve-root", "file"}, want: false},
		{name: "file name containing the same letters", args: []string{"-v", "rf"}, want: false},
		{name: "flags without a path", args: []string{"-rf"}, want: false},
		{name: "no arguments", args: nil, want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, matched := MatchRule("rm", tc.args, watchlist.DefaultRules)

			assert.Equal(t, tc.want, matched)
		})
	}
}

func TestMatchRule_CustomRules(t *testing.T) {
	testCases := []struct {
		name    string
		rule    watchlist.Rule
		command string
		args    []string
		want    bool
	}{
		{
			name:    "combined flag rule ignores letter order",
			rule:    watchlist.Rule{Command: "git", FlagsContain: []string{"-fd"}},
			command: "git",
			args:    []string{"clean", "-dfx"},
			want:    true,
		},
		{
			name:    "combined flag rule needs every letter",
			rule:    watchlist.Rule{Command: "git", FlagsContain: []string{"-fd"}},
			command: "git",
			args:    []string{"clean", "-f"},
			want:    false,
		},
		{
			name:    "short flag case matters",
			rule:    watchlist.Rule{Command: "chmod", FlagsContain: []string{"-R"}},
			command: "chmod",
			args:    []string{"-r", "file"},
			want:    false,
		},
		{
			name:    "long flag must match exactly",
			rule:    watchlist.Rule{Command: "git", FlagsContain: []string{"--force"}},
			command: "git",
			args:    []string{"push", "--force-with-lease"},
			want:    false,
		},
		{
			name:    "single dash word flag",
			rule:    watchlist.Rule{Command: "find", FlagsContain: []string{"-delete"}},
			command: "find",
			args:    []string{".", "-type", "f", "-delete"},
			want:    true,
		},
		{
			name:    "lone dash is not a flag",
			rule:    watchlist.Rule{Command: "cat", FlagsContain: []string{"-"}},
			command: "cat",
			args:    []string{"-n"},
			want:    false,
		},
		{
			name:    "argument values must match exactly",
			rule:    watchlist.Rule{Command: "chmod", ArgsMatch: []string{"777"}},
			command: "chmod",
			args:    []string{"0777", "file"},
			want:    false,
		},
		{
			name:    "argument value matches",
			rule:    watchlist.Rule{Command: "chmod", ArgsMatch: []string{"777"}},
			command: "chmod",
			args:    []string{"777", "file"},
			want:    true,
		},
		{
			name:    "different command",
			rule:    watchlist.Rule{Command: "rm"},
			command: "ls",
			args:    []string{"-rf"},
			want:    false,
		},
		{
			name:    "empty command",
			rule:    watchlist.Rule{Command: ""},
			command: " ",
			want:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, matched := MatchRule(tc.command, tc.args, []watchlist.Rule{tc.rule})

			assert.Equal(t, tc.want, matched)
		})
	}
}
