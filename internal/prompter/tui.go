package prompter

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// runTUIConfirmFn launches the Bubble Tea confirmation program and returns
// the user's choice.
var runTUIConfirmFn = func(message string) (confirmed bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("tui confirm panic: %v", r)
		}
	}()

	final, runErr := tea.NewProgram(newConfirmModel(message)).Run()
	if runErr != nil {
		return false, runErr
	}
	cm, ok := final.(confirmModel)
	if !ok {
		return false, fmt.Errorf("unexpected model type %T from tea.Program", final)
	}
	return cm.confirmed, nil
}
