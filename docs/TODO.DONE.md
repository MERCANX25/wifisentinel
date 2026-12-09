# TODO.DONE — WiFi Sentinel

> **Recording Rules:**  
> 1. **Reverse Chronological:** Always prepend the latest finished item at the **top**.  
> 2. **Repeatable Verification (No Raw Log Dumps):** Record the **repeatable command + short result**; not raw logs. CI is authoritative.  
> 3. **Sync with `TODO.md`.**  
> 4. **Timestamp:** `YYYY-MM-DD HH:MM` local; include timezone.  
> 5. **Rolling Window:** last 10–15; archive to `docs/archive/todo.done/YYYY-MM.md`.  
> 6. **Archive Read Rule.**

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions -->

---

### [2026-12-09 18:55 +03:00] - CI green on all OSes + version fallback
- **Changes:** `config_test` skips POSIX 0600 check on Windows; `TestDaemonSingleInstance` waits for the background daemon before TempDir cleanup (macOS race); `release.yml` YAML fixed (`fallback: make` in a plain scalar broke parsing, so every push showed a failed Release run); `buildinfo.Version` default 0.1.1 + `go install ...@vX.Y.Z` reads the module version.
- **Verification:** GitHub Actions CI run 48339800341: 6/6 jobs success (ubuntu, windows, macos, cross-compile, gitleaks, checks); `go test -count=1 ./... -> ok`.

### [2026-12-09 03:30 +03:00] - v0.1.1 released (clean history)
- **Changes:** History squashed to one commit, old v0.1.0 tag/release removed, `v0.1.1` published with 6 archives + `checksums.txt` (decision A in `docs/ASK.md` S1).
- **Verification:** `gh release view v0.1.1` lists 6 archives + checksums.txt.

### [2026-12-09 05:02 +03:00] — Feedback-driven rework + verification
- **Changes:** Applied review findings: removed tracked `wifisentinel` binary + `.env.example`, `wifisentinel.desktop`, `cmd/wifisentinel/commands/`; added `internal/cli`, `internal/flow`, `internal/recover`, `internal/update`, `internal/logx/safe.go`; rewritten `internal/state` (portal/ladder/cooldown/failback/persist); probe per-URL checks; config `Cmd`, portal/failover/rate-limit keys; launchers (`.cmd`, `.command`, `.desktop`, sh); `plugin.yaml`; `.goreleaser.yaml`; `Makefile`; hooks; CI; `scripts/check.sh`, `scripts/check-leaks.sh`; `tools/build`; README + README.tr + CHANGELOG + conventions docs; `.gitignore`. 
- **Root Cause / Problem:** Full review found broken build, stubs, hygiene leaks, CLI contract mismatches, missing safety (H1/H2/H3/H4/H10), docs inaccuracies, missing packaging.
- **Verification:** `make verify → 34 PASS, 0 FAIL + ALL_OK`, `go test -race -count=1 ./... → ok`, `make dist VERSION=0.1.0 → 6 artifacts + checksums`, `go build -trimpath`, `strings ... grep -cE '/home/|/mnt/' → 0`, cross `GOOS={linux,windows,darwin} GOARCH={amd64,arm64} go build ./...`. 
- **Feature:** core + cli + logx + packaging + docs + release-prep

### [2026-12-09 05:01 +03:00] — CLI restructure + safe logging + tests
- **Changes:** `cmd/wifisentinel/main.go` slim; `internal/cli`; `settings show/set/preset/init/keys`; `logs export`; `doctor`; `version`, `paths`, `status`; `SafeSSID`. 
- **Verification:** `go test ./internal/cli/ -count=1 → ok`; manual `help`, `version`, `paths`, `status`, `settings`. 
- **Feature:** cli
