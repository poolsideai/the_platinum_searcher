package terminal

import "os"

// IsTerminal reports whether file is connected to an interactive terminal.
func IsTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	return isTerminal(file)
}
