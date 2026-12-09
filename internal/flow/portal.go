package flow

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/Mefamex/wifisentinel/internal/config"
	"github.com/Mefamex/wifisentinel/internal/state"
)

// PortalHelperTimeout bounds one portal-helper invocation.
const PortalHelperTimeout = 5 * time.Second

// PortalHelperMaxOutput limits captured helper output.
const PortalHelperMaxOutput = 64 * 1024

// RunPortalHelper runs the configured argv (no shell) and parses the helper's
// JSON output. Missing config, timeouts, errors or unknown output return
// HelperUnknown. It never injects into a shell.
func RunPortalHelper(ctx context.Context, cmd config.Cmd) state.HelperStatus {
	if len(cmd) == 0 || strings.TrimSpace(cmd[0]) == "" {
		return state.HelperUnknown
	}
	ctx, cancel := context.WithTimeout(ctx, PortalHelperTimeout)
	defer cancel()

	c := exec.CommandContext(ctx, cmd[0], cmd[1:]...)
	// Capture at most 64 KiB.
	buf := &limitedBuffer{limit: PortalHelperMaxOutput}
	c.Stdout = buf
	c.Stderr = io.Discard
	c.Stdin = nil

	if err := c.Run(); err != nil {
		return state.HelperUnknown
	}
	return state.ParseHelperStatus(buf.String())
}

// limitedBuffer caps output size.
type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	remaining := l.limit - l.buf.Len()
	if remaining > 0 {
		if len(p) > remaining {
			p = p[:remaining]
		}
		l.buf.Write(p)
	}
	return n, nil // report full write to avoid breaking writer contracts
}

func (l *limitedBuffer) String() string { return l.buf.String() }
