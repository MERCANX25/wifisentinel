//go:build windows

package open

import (
	"os/exec"
)

// Open opens a file or directory in Explorer.
func Open(path string) error {
	cmd := exec.Command("cmd", "/c", "start", "", path)
	return cmd.Start()
}
