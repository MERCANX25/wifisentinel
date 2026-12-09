//go:build linux

// Package open launches the OS handler for files and folders.
package open

import "os/exec"

// Open opens a file or directory in the platform file manager.
func Open(path string) error {
	cmd := exec.Command("xdg-open", path)
	return cmd.Start()
}
