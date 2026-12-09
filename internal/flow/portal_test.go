package flow

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Mefamex/wifisentinel/internal/config"
	"github.com/Mefamex/wifisentinel/internal/state"
)

func TestParseHelperContract(t *testing.T) {
	if got := state.ParseHelperStatus(`{"state":"connected","last_error":"captcha_required earlier"}`); got != state.HelperConnected {
		t.Fatalf("%s", got)
	}
}

func TestRunPortalHelperEmptyCmd(t *testing.T) {
	if got := RunPortalHelper(context.Background(), nil); got != state.HelperUnknown {
		t.Fatalf("nil cmd %s", got)
	}
	if got := RunPortalHelper(context.Background(), config.Cmd{}); got != state.HelperUnknown {
		t.Fatalf("empty cmd %s", got)
	}
}

func TestRunPortalHelperTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell sleep differs")
	}
	start := time.Now()
	got := RunPortalHelper(context.Background(), config.Cmd{"sleep", "10"})
	if got != state.HelperUnknown {
		t.Fatalf("want unknown got %s", got)
	}
	if time.Since(start) > 8*time.Second {
		t.Fatalf("timeout not honored: %s", time.Since(start))
	}
}

func TestRunPortalHelperJSON(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell echo differs")
	}
	script := t.TempDir() + "/ok.sh"
	os.WriteFile(script, []byte("#!/bin/sh\necho '{\"state\":\"login_in_progress\"}'\n"), 0o755)
	if got := RunPortalHelper(context.Background(), config.Cmd{"sh", script}); got != state.HelperLoginInProgress {
		t.Fatalf("want login_in_progress got %s", got)
	}
}

func TestRunPortalHelperNoShellInjection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell syntax differs")
	}
	marker := t.TempDir() + "/pwned"
	arg := "x; touch " + marker + "; echo"
	_ = RunPortalHelper(context.Background(), config.Cmd{"sh", "-c", "echo ok", arg})
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("shell injection occurred!")
	}
}
