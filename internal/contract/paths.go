// Package contract defines the stable machine-readable contracts shared with
// NerveDispatch: filesystem paths and the status snapshot.
package contract

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// SchemaVersion is the version of the JSON contracts in this package.
const SchemaVersion = 1

// App is the canonical application identifier.
const App = "wifisentinel"

// Paths is the `paths --json` payload.
type Paths struct {
	SchemaVersion int    `json:"schema_version"`
	App           string `json:"app"`
	Version       string `json:"version"`
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	ConfigFile    string `json:"config_file"`
	LogDir        string `json:"log_dir"`
	StateDir      string `json:"state_dir"`
	LockFile      string `json:"lock_file"`
}

// Resolve returns the platform-standard paths for the current operating
// system. The version argument is embedded in the payload for consumers.
func Resolve(version string) (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve home directory: %w", err)
	}

	p := Paths{
		SchemaVersion: SchemaVersion,
		App:           App,
		Version:       version,
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
	}

	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		stateDir := filepath.Join(base, App)
		p.ConfigFile = filepath.Join(stateDir, "config.yaml")
		p.LogDir = filepath.Join(stateDir, "logs")
		p.StateDir = stateDir
		p.LockFile = filepath.Join(stateDir, App+".lock")

	case "darwin":
		stateDir := filepath.Join(home, "Library", "Application Support", App)
		p.ConfigFile = filepath.Join(stateDir, "config.yaml")
		p.LogDir = filepath.Join(home, "Library", "Logs", App)
		p.StateDir = stateDir
		p.LockFile = filepath.Join(stateDir, App+".lock")

	default: // linux and other unix-like systems
		configBase := os.Getenv("XDG_CONFIG_HOME")
		if configBase == "" {
			configBase = filepath.Join(home, ".config")
		}
		stateBase := os.Getenv("XDG_STATE_HOME")
		if stateBase == "" {
			stateBase = filepath.Join(home, ".local", "state")
		}
		stateDir := filepath.Join(stateBase, App)
		p.ConfigFile = filepath.Join(configBase, App, "config.yaml")
		p.LogDir = filepath.Join(stateDir, "logs")
		p.StateDir = stateDir

		runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
		if runtimeDir == "" {
			p.LockFile = filepath.Join(stateDir, App+".lock")
		} else {
			p.LockFile = filepath.Join(runtimeDir, App+".lock")
		}
	}

	return p, nil
}

// EnsureDirs creates the config, state and log directories with safe mode.
func (p Paths) EnsureDirs() error {
	dirs := []string{
		filepath.Dir(p.ConfigFile),
		p.StateDir,
		p.LogDir,
		filepath.Dir(p.LockFile),
	}
	seen := map[string]struct{}{}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if _, ok := seen[dir]; ok {
			continue
		}
		seen[dir] = struct{}{}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}
	return nil
}

// RuntimeFile is where the daemon persists its last snapshot.
func (p Paths) RuntimeFile() string {
	return filepath.Join(p.StateDir, "runtime.json")
}

// LogFile is the current base log file.
func (p Paths) LogFile() string {
	return filepath.Join(p.LogDir, App+".log")
}
