package prompter

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/cod3ddy/gynx/internal/visibletext"
)

// Confirm asks for interactive consent via a Bubble Tea prompt, falling back
// to a plain-text y/N prompt if the TUI fails to initialize.
func Confirm(message string) bool {
	message = visibletext.EscapeBlock(message)

	if confirmed, err := runTUIConfirmFn(message); err == nil {
		return confirmed
	}
	return legacyConfirm(message)
}

// legacyConfirm is the original bufio-based y/N prompt
// for non-tty edge cases that slip past isInteractiveFn or an unexpected bubbletea error.
func legacyConfirm(message string) bool {
	fmt.Printf("%s [y/N]: ", message)

	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return false
	}

	v := strings.ToLower(strings.TrimSpace(input))
	return v == "y" || v == "yes"
}
