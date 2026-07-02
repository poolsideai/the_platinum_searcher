package terminal

import (
	"os"
	"testing"
)

func TestIsTerminalNil(t *testing.T) {
	if IsTerminal(nil) {
		t.Fatal("nil file reported as terminal")
	}
}

func TestIsTerminalRegularFile(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "terminal-test")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	if IsTerminal(file) {
		t.Fatal("regular file reported as terminal")
	}
}
