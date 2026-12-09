package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Mefamex/wifisentinel/internal/config"
)

// settings show must list every key that settings keys/set accept (#3).
func TestSettingsShowListsAllKeys(t *testing.T) {
	t.Setenv("WIFISENTINEL_CONFIG", t.TempDir()+"/missing.yaml")
	var out bytes.Buffer // human output goes to stderr (App.printf)
	a := &App{Out: &bytes.Buffer{}, ErrOut: &out}
	if code := a.cmdSettingsShow(nil); code != ExitOK {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	for _, key := range config.Keys() {
		if !strings.Contains(out.String(), "  "+key+":") {
			t.Errorf("settings show is missing %q", key)
		}
	}
}
