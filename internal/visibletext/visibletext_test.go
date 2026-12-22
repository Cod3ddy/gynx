package visibletext

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEscape(t *testing.T) {
	testCases := []struct {
		name      string
		text      string
		wantLine  string
		wantBlock string
	}{
		{name: "empty", text: "", wantLine: "", wantBlock: ""},
		{name: "plain text", text: "rm -rf dir", wantLine: "rm -rf dir", wantBlock: "rm -rf dir"},
		{name: "other languages and emoji", text: "héllo 世界 ✅", wantLine: "héllo 世界 ✅", wantBlock: "héllo 世界 ✅"},
		{name: "quotes and backslashes", text: `"a" \b`, wantLine: `"a" \b`, wantBlock: `"a" \b`},
		{name: "tab", text: "a\tb", wantLine: "a\tb", wantBlock: "a\tb"},
		{name: "line break", text: "a\nb", wantLine: `a\nb`, wantBlock: "a\nb"},
		{name: "windows line ending", text: "a\r\n", wantLine: `a\r\n`, wantBlock: "a\\r\n"},
		{name: "escape", text: "\x1b[31m", wantLine: `\x1b[31m`, wantBlock: `\x1b[31m`},
		{name: "backspace and delete", text: "a\b\x7f", wantLine: `a\b\x7f`, wantBlock: `a\b\x7f`},
		{name: "invalid byte", text: "a\xffb", wantLine: `a\xffb`, wantBlock: `a\xffb`},
		{name: "real replacement character", text: "a\ufffdb", wantLine: "a\ufffdb", wantBlock: "a\ufffdb"},
		{name: "text direction override", text: "a\u202eb", wantLine: `a\u202eb`, wantBlock: `a\u202eb`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantLine, EscapeLine(tc.text))
			assert.Equal(t, tc.wantBlock, EscapeBlock(tc.text))
			assert.Equal(t, tc.wantBlock, EscapeBlock(EscapeBlock(tc.text)))
		})
	}
}
