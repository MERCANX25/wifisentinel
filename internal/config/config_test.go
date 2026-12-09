package config

import (
	"os"
	"runtime"
	"testing"
)

func TestDefaultsValid(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}

func TestRenderValid(t *testing.T) {
	rendered := Render(Default())
	// parse it back
	tmp := t.TempDir() + "/config.yaml"
	if err := os.WriteFile(tmp, []byte(rendered), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := LoadFile(tmp)
	if err != nil {
		t.Fatalf("rendered template does not reload: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("rendered template invalid: %v", err)
	}
}

func TestLoadFileMissingReturnsDefaults(t *testing.T) {
	cfg, _, err := LoadFile(t.TempDir() + "/nope.yaml")
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}

func TestUnknownKeyRejected(t *testing.T) {
	tmp := t.TempDir() + "/c.yaml"
	os.WriteFile(tmp, []byte("bogus: 1\n"), 0o600)
	if _, _, err := LoadFile(tmp); err == nil {
		t.Fatalf("unknown key should error")
	}
}

func TestEnvPrecedence(t *testing.T) {
	tmp := t.TempDir() + "/c.yaml"
	os.WriteFile(tmp, []byte("interval_sec: 30\nssid: FromFile\n"), 0o600)
	t.Setenv("WIFISENTINEL_INTERVAL_SEC", "45")
	t.Setenv("WIFISENTINEL_SSID", "FromEnv")
	cfg, _, err := LoadFile(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IntervalSec != 45 || cfg.SSID != "FromEnv" {
		t.Fatalf("env precedence failed: %+v", cfg)
	}
}

func TestValidationRanges(t *testing.T) {
	cfg := Default()
	cfg.IntervalSec = 0
	if err := cfg.Validate(); err == nil {
		t.Fatalf("interval 0 should fail")
	}
	cfg = Default()
	cfg.Probes = nil
	if err := cfg.Validate(); err == nil {
		t.Fatalf("no probes should fail")
	}
	cfg = Default()
	cfg.Probes = []string{"notaurl"}
	if err := cfg.Validate(); err == nil {
		t.Fatalf("bad probe url should fail")
	}
}

func TestSet(t *testing.T) {
	cfg := Default()
	if err := Set(&cfg, "interval_sec", "30"); err != nil {
		t.Fatal(err)
	}
	if cfg.IntervalSec != 30 {
		t.Fatalf("interval=%d", cfg.IntervalSec)
	}
	if err := Set(&cfg, "failover_enabled", "true"); err != nil {
		t.Fatal(err)
	}
	if !cfg.FailoverEnabled {
		t.Fatalf("failover not set")
	}
	if err := Set(&cfg, "exclude_ssids", "a,b,c"); err != nil {
		t.Fatal(err)
	}
	if len(cfg.ExcludeSSIDs) != 3 {
		t.Fatalf("exclude=%v", cfg.ExcludeSSIDs)
	}
	if err := Set(&cfg, "unknown_key", "x"); err == nil {
		t.Fatalf("unknown key should fail")
	}
}

func TestPresetsValid(t *testing.T) {
	for _, name := range PresetNames() {
		cfg := Default()
		if err := ApplyPreset(&cfg, name); err != nil {
			t.Fatalf("preset %s error %v", name, err)
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("preset %s invalid %v", name, err)
		}
	}
	if err := ApplyPreset(new(Config), "nope"); err == nil {
		t.Fatalf("unknown preset should fail")
	}
}

func TestSecretRedacts(t *testing.T) {
	s := Secret("supersecret")
	if s.String() != "***" || s.GoString() != "***" {
		t.Fatalf("secret exposed")
	}
	if got := s.LogValue().String(); got != "***" {
		t.Fatalf("log value %q", got)
	}
}

func TestCmdScalarOrList(t *testing.T) {
	tmp := t.TempDir() + "/c.yaml"
	os.WriteFile(tmp, []byte("portal_helper_status_cmd: [gsbwifi-alive, status, --json]\n"), 0o600)
	cfg, _, err := LoadFile(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.PortalHelperStatusCmd) != 3 || cfg.PortalHelperStatusCmd[0] != "gsbwifi-alive" {
		t.Fatalf("list parse %+v", cfg.PortalHelperStatusCmd)
	}

	os.WriteFile(tmp, []byte("portal_helper_status_cmd: gsbwifi-alive status --json\n"), 0o600)
	cfg, _, err = LoadFile(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.PortalHelperStatusCmd) != 3 {
		t.Fatalf("scalar split %+v", cfg.PortalHelperStatusCmd)
	}
}

func TestSaveAtomic0600(t *testing.T) {
	tmp := t.TempDir() + "/c.yaml"
	cfg := Default()
	cfg.IntervalSec = 42
	if err := Save(tmp, cfg); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(tmp)
	// Windows has no POSIX permission bits; os.Stat reports 0666 there.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode=%o", info.Mode().Perm())
	}
	cfg2, _, err := LoadFile(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.IntervalSec != 42 {
		t.Fatalf("interval=%d", cfg2.IntervalSec)
	}
}
