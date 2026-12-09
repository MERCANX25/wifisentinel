//go:build darwin

package open

import "os/exec"

// Open opens a file or directory in Finder.
func Open(path string) error {
	cmd := exec.Command("open", path)
	return cmd.Start()
}
