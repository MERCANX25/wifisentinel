package flow

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Mefamex/wifisentinel/internal/config"
	"github.com/Mefamex/wifisentinel/internal/contract"
	"github.com/Mefamex/wifisentinel/internal/logx"
	"github.com/Mefamex/wifisentinel/internal/probe"
	"github.com/Mefamex/wifisentinel/internal/update"
	"github.com/Mefamex/wifisentinel/internal/wifi"
)

func testPaths(t *testing.T) contract.Paths {
	tmp := t.TempDir()
	return contract.Paths{
		ConfigFile: tmp + "/config.yaml",
		LogDir:     tmp + "/logs",
		StateDir:   tmp,
		LockFile:   tmp + "/wifisentinel.lock",
	}
}

func TestDaemonOnceWithMock(t *testing.T) {
	mock := wifi.NewMockAdapter()
	mock.SetStatus(wifi.LinkStatus{Device: "wlan0", SSID: "A", IPv4: "192.0.2.1", Connected: true})
	cfg := config.Default()
	cfg.IntervalSec = 1
	cfg.PortalGraceSec = 30
	paths := testPaths(t)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	// Feed a healthy observation. We can't inject probe result; rely on real
	// probe which would hit the network. Instead verify structure runs one
	// cycle + runtime saved. We accept no actions.
	err := RunDaemon(context.Background(), Options{
		Cfg: cfg, Paths: paths, Adapter: mock, Logger: logx.Discard(), Device: "wlan0", Once: true,
		Probe: func(context.Context, wifi.Adapter, string, config.Config) (probe.Result, error) {
			return probe.Result{L7: probe.L7Result{Kind: probe.KindOK}, Layers: contract.Layers{L2Link: "ok", L3IP: "ok", L7DNS: "ok", L7HTTP: "ok"}}, nil
		},
	})
	if err != nil {
		t.Fatalf("RunDaemon once error: %v", err)
	}
	if _, err := readFileCheck(paths.RuntimeFile()); err != nil {
		t.Fatalf("runtime not written: %v", err)
	}
}

func readFileCheck(path string) (string, error) {
	b, err := os.ReadFile(path)
	return string(b), err
}

func TestDaemonCancellationReturnsQuickly(t *testing.T) {
	mock := wifi.NewMockAdapter()
	mock.SetStatus(wifi.LinkStatus{Device: "wlan0", SSID: "A", IPv4: "192.0.2.1", Connected: true})
	cfg := config.Default()
	cfg.IntervalSec = 3600
	paths := testPaths(t)
	_ = paths.EnsureDirs()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		_ = RunDaemon(ctx, Options{Cfg: cfg, Paths: paths, Adapter: mock, Logger: logx.Discard(), Device: "wlan0", MaxLoops: 0})
		close(done)
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("did not return within 500ms of cancellation")
	}
}

func TestDaemonSingleInstance(t *testing.T) {
	mock := wifi.NewMockAdapter()
	cfg := config.Default()
	paths := testPaths(t)
	_ = paths.EnsureDirs()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	// Stop the first daemon and wait for it to exit before t.TempDir cleanup;
	// otherwise it may still write state files (seen on macOS CI).
	defer func() { cancel(); <-done }()
	go func() {
		defer close(done)
		_ = RunDaemon(ctx, Options{Cfg: cfg, Paths: paths, Adapter: mock, Logger: logx.Discard(), Device: "x"})
	}()
	time.Sleep(100 * time.Millisecond)

	err := RunDaemon(context.Background(), Options{Cfg: cfg, Paths: paths, Adapter: mock, Logger: logx.Discard(), Device: "x", Once: true})
	if err != ErrAlreadyRunning {
		t.Fatalf("want ErrAlreadyRunning got %v", err)
	}
}

var _ = probe.KindOK

func TestDaemonUpdateCheckOncePerDayWhenHealthy(t *testing.T) {
	mock := wifi.NewMockAdapter()
	mock.SetStatus(wifi.LinkStatus{Connected: true, SSID: "Home", IPv4: "192.168.1.10", InterfaceUp: true, RadioOn: true})
	cfg := config.Default()
	cfg.IntervalSec = 1
	cfg.UpdateCheckEnabled = true
	paths := testPaths(t)
	_ = paths.EnsureDirs()

	calls := 0
	check := func(context.Context) update.Result {
		calls++
		return update.Result{Current: "0.1.1", Latest: "9.9.9", UpdateAvailable: true, URL: "https://example.invalid"}
	}

	err := RunDaemon(context.Background(), Options{
		Cfg: cfg, Paths: paths, Adapter: mock, Logger: logx.Discard(), Device: "wlan0", MaxLoops: 3,
		UpdateCheck: check,
		Probe: func(context.Context, wifi.Adapter, string, config.Config) (probe.Result, error) {
			return probe.Result{L7: probe.L7Result{Kind: probe.KindOK}}, nil
		},
	})
	if err != nil {
		t.Fatalf("RunDaemon error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("want update check called exactly once (24h gate), got %d calls", calls)
	}
}

func TestDaemonUpdateCheckDisabled(t *testing.T) {
	mock := wifi.NewMockAdapter()
	mock.SetStatus(wifi.LinkStatus{Connected: true, SSID: "Home", IPv4: "192.168.1.10", InterfaceUp: true, RadioOn: true})
	cfg := config.Default()
	cfg.IntervalSec = 1
	cfg.UpdateCheckEnabled = false
	paths := testPaths(t)
	_ = paths.EnsureDirs()

	calls := 0
	check := func(context.Context) update.Result {
		calls++
		return update.Result{Current: "0.1.1", Latest: "9.9.9", UpdateAvailable: true, URL: "https://example.invalid"}
	}

	err := RunDaemon(context.Background(), Options{
		Cfg: cfg, Paths: paths, Adapter: mock, Logger: logx.Discard(), Device: "wlan0", MaxLoops: 3,
		UpdateCheck: check,
		Probe: func(context.Context, wifi.Adapter, string, config.Config) (probe.Result, error) {
			return probe.Result{L7: probe.L7Result{Kind: probe.KindOK}}, nil
		},
	})
	if err != nil {
		t.Fatalf("RunDaemon error: %v", err)
	}
	if calls != 0 {
		t.Fatalf("want update check never called when disabled, got %d calls", calls)
	}
}

func TestDaemonUpdateCheckSkippedInOnce(t *testing.T) {
	mock := wifi.NewMockAdapter()
	mock.SetStatus(wifi.LinkStatus{Connected: true, SSID: "Home", IPv4: "192.168.1.10", InterfaceUp: true, RadioOn: true})
	cfg := config.Default()
	cfg.IntervalSec = 1
	cfg.UpdateCheckEnabled = true
	paths := testPaths(t)
	_ = paths.EnsureDirs()

	calls := 0
	check := func(context.Context) update.Result {
		calls++
		return update.Result{Current: "0.1.1", Latest: "9.9.9", UpdateAvailable: true, URL: "https://example.invalid"}
	}

	err := RunDaemon(context.Background(), Options{
		Cfg: cfg, Paths: paths, Adapter: mock, Logger: logx.Discard(), Device: "wlan0", Once: true,
		UpdateCheck: check,
		Probe: func(context.Context, wifi.Adapter, string, config.Config) (probe.Result, error) {
			return probe.Result{L7: probe.L7Result{Kind: probe.KindOK}}, nil
		},
	})
	if err != nil {
		t.Fatalf("RunDaemon error: %v", err)
	}
	if calls != 0 {
		t.Fatalf("want update check skipped in --once, got %d calls", calls)
	}
}
