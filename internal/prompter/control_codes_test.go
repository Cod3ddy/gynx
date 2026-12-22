package prompter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfirm_ControlCodesAreMadeVisible(t *testing.T) {
	testCases := []struct {
		name    string
		message string
		want    string
	}{
		{name: "window title code", message: "+\x1b]0;PWNED\x07", want: `+\x1b]0;PWNED\a`},
		{name: "clear screen code", message: "+\x1b[2J", want: `+\x1b[2J`},
		{name: "carriage return", message: "+safe\rrm", want: `+safe\rrm`},
		{name: "single character escape introducer", message: "+\u009b2J", want: `+\u009b2J`},
		{name: "raw byte escape introducer", message: "+\x9b2J", want: `+\x9b2J`},
		{name: "text direction override", message: "+a\u202eb", want: `+a\u202eb`},
		{name: "ordinary text is unchanged", message: "-héllo 世界 ✅\n+\tindented", want: "-héllo 世界 ✅\n+\tindented"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resetTUIHook(t)
			var shown string
			runTUIConfirmFn = func(message string) (bool, error) {
				shown = message
				return false, nil
			}

			Confirm(tc.message)

			assert.Equal(t, tc.want, shown)
		})
	}
}
