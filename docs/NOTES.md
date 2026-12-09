# NOTES — Engineering Memory and Technical Constraints

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions -->

## 1. Architecture Decisions and Trade-offs

- **Split:** `probe` measures, `state` decides, `recover` applies, `flow` wires. `probe` + `state` never modify the network. `recover` executes `state.Action`; it never decides.
- **Single-instance lock** before any network-changing action; atomic `runtime.json` (contract) + `machine.json` (machine persistence); `/tmp` not used for lock; `$XDG_RUNTIME_DIR` first on Linux.
- **Cancellation** uses `context.Context`; interruptible `sleep`; `signal.NotifyContext`; on shutdown flush state, release lock, close logs. `CycleRadio` cancellation attempts `EnsureRadioOn`.
- **Config:** `env > YAML > defaults`; YAML parsed, never sourced; strict known keys; validated ranges; atomic `0600`; `WIFISENTINEL_CONFIG`; `Render` template; embedded `config.example.yaml`. 
- **Logging:** `slog`; RFC3339; `version`,`os`,`arch`; size rotation 2MB×5; `Secret`; `SafeSSID`; `logs export` per-export salt; `standard`/`strict`; no raw SSID injection; `untrusted_fields`. Live logs use `SafeSSID`; pseudonymization only for export.
- **Portal safety:** `portal_grace`; `portal_blocked`; per-network `cooldown`; `portalNetworks` 24h + `portal_ssids`; at most one `renew_dhcp` per cooldown on portal-marked; `portal_helper_status_cmd` argv JSON `state`; no shell. Original reason: portal networks + sibling login helpers would otherwise loop re-login → account lock.
- **Rate limits:** `max_actions_per_hour`, `max_radio_cycles_per_hour`, exponential backoff, `slow_retry` cap. 
- **Recovery legality:** no `modprobe -r`, no `reboot`, no auto BSSID roaming, no auto `rfkill unblock`, no password login, no random MAC toggles, no auto metered. `rssi_warn_dbm` warning only.
- **Failover:** `failover_enabled`; candidate filtering; `metered`, `exclude`, `cooldown`, `visible`, `priority`; `metered_ssids`. Failback hysteresis.

## 2. Discarded Approaches (Dead Ends)

- `nmcli monitor` event-only monitoring rejected; periodic layered probes chosen.
- `cmd/wifisentinel/commands/` over-fragmentation dropped; `internal/cli`.
- `logx` duplicates `Tail*`, `HumanBytes`, `Summary`, `FormatLogLine`, `Logger.Log`, `LogWithFields`, `Redactor.Rotator` removed. `Logger` wrapper removed; returns `*slog.Logger`.
- `.env` + `.env.example` removed; no secrets. 
- `docs/ASKED/cgo-enabled.md` dropped; recorded as constraint.
- `plan.md` private; not in public history. 
- Portal `substring` helper matching replaced with JSON `state`.
- Connect on portal networks blocked.
- justfile not chosen; Makefile.

## 3. Verified Constraints and Thresholds

- `go` directive `1.27.4`; binary `CGO_ENABLED=0`; `-trimpath`. Single binary; no CGO.
- Linux NetworkManager required; `nmcli` + `iw` (RSSI); `rfkill`; `LC_ALL=C`. Linux verified. `nmcli` profile name != SSID; `GENERAL.CONNECTION` not used as SSID; `GENERAL.STATE` checked `100 (connected)`; `802-11-wireless.ssid`. Gateway filtered per interface. 
- Windows: Win11 24H2+ location permission hides SSID/BSSID. `errorSharingViolation=32`. `netsh` output localization; English+Turkish keys; `ipconfig /renew` + `route print`; elevated actions return `ErrNeedsAdmin`/logged; `CycleRadio` needs elevated prompt; `EnsureRadioOn` uses real interface. **Not real-device verified.**
- macOS: macOS 14+ `<redacted>`/empty SSID; `networksetup -getairportnetwork`; location permission requires signed app bundle; reduced L3/L7-only mode; don't `disconnect` by `airportpower off`; don't run `system_profiler` per poll; `ipconfig` may need admin. **Not real-device verified.**
- Captive portal probes: 4 URLs; `generate_204`→204; `success.txt`→200 "success"; `connecttest.txt`→200 "Microsoft Connect Test"; unknown→2xx; other 200=portal; 3xx portal; `Location` host only 64; DNS all hosts; per URL 3s. 
- `SafeSSID` max 32 bytes; control + invalid UTF-8 escape; quoted; bound. 
- `status` `state` lowercase; `schema_version` integer 1; SSID safe. 
- `Failover` default `failover_enabled=false`; `failback` inert when failover off. 
- Release remote actions NOT performed by agent; require explicit approval. `v0.1.0` remote tag/release pre-exists; local tag history was rewritten; remote cleanup commands prepared in `docs/ASK.md` S1. 

## 4. Platform Quirks and Gotchas

- `systemd` user unit; no `sudo`; `WIFISENTINEL_*`; `Reload`. 
- Linux `.desktop` `Terminal=true`; `%k`; `wifisentinel-launcher.sh`. Windows `.cmd` CRLF + `chcp 65001`. macOS `.command` + `Kapatmak için Enter`.
- Unsigned binaries: Windows SmartScreen `More info -> Run anyway`; macOS Gatekeeper right-click `Open` or `xattr -d com.apple.quarantine`. 
- Randomized MAC on portal networks can drop session; disable per-network randomized MAC; `keepalive_sec` default 0. 
- Metered / phone hotspot: set `metered_ssids`, `exclude_ssids`. 

## 5. Lessons Learned and Heuristics

- **No verification theater.** Run `go vet`, `go test -race`, `make verify`, `make dist`, real binary `--help`, `paths`, `status`, `settings`, `doctor`. Record real outputs. 
- **No stubs in advertised commands.** 
- **No remote push/tag/release delete/force without approval.** Local history cleanup only. 
- **Atomic commits.** 
- **"Gizli dosyayı amend ile çıkardıysan etiketleri de kontrol et"** — check `git tag --contains`. 
- **"-trimpath olmadan binary kişisel yol sızdırır"** — verify `strings`. 
- **Self-update rule (future):** verify SHA-256 from checksums.txt (same release, HTTPS); never run unverified download. 
- **Feature docs in same commit.**
