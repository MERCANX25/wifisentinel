# CHANGELOG — WiFi Sentinel

> **Recording Rules:**  
> 1. **Written for Readers:** Answers *"what changed and how does it affect me?"* Not a raw git log dump—group related commits into concise bullets.  
> 2. **Reverse Chronological:** Always prepend the latest entry at the **top**.  
> 3. **Heading Format:** `## YYYY-MM-DD | v0.1.1 | summary title`.  
> 4. **Bullet Format:** `- **short label :** description`.  
> 5. **Call Out Key Impacts:** `Removed`, `Renamed`, `Security`, `Breaking Change`.  
> 6. **Difference from `TODO.DONE.md`:** engineering log (task + verification); CHANGELOG summarizes only user-facing outcomes.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions — latest version and other templates live there. -->

---

## 2026-12-09 | v0.1.1 | working engine, safe CLI and clean public history

- **Breaking Change — CLI naming :** Primary commands are `run`, `once`, `probe`, `status`, `paths`, `priority`, `settings`, `logs`, `doctor`, `reconnect`, `version`, `help`, `update`. `settings` uses `show`, `set`, `preset`, `init`, `keys`. `settings set key value` or `key=value`. `logs export`. `logs --export`, `settings --edit`, `settings --preset`, `settings --show`, `--once`, `--probe`, `--current`, `--daemon`, `--help`, `--version` remain hidden aliases. `--redact-level` accepted for `logs export`, `--level` preferred.
- **Safety limits :** New settings `max_actions_per_hour`, `max_radio_cycles_per_hour`, `portal_ssids`, `update_check_enabled`. Portal-marked networks cannot receive disruptive recovery. Hard rate limiting for disruptive actions. Slow retry backoff. Graceful shutdown restores radio after cancelled radio cycles.
- **Contracts :** `status --json` and `paths --json` emit real `schema_version: 1` JSON. Safe-encoded SSIDs; `untrusted_fields`. `paths` shows `config_file`, `log_dir`, `state_dir`, `lock_file`.
- **Config :** `settings init`, presets (`home`, `office`, `travel`, `aggressive`, `minimal`). `portal_helper_status_cmd` accepts argv list; reads JSON `state`. Env `WIFISENTINEL_*`. 
- **Logging :** rotation, redaction (`standard`, `strict`), `SafeSSID`, `logs export` preview + `--yes`. 
- **Cross-platform :** Linux verified; Windows/macOS experimental adaptors. Six cross-compile targets. Launchers (`.cmd`, `.command`, `.desktop`, sh). `.goreleaser.yaml`, `Makefile`, `plugin.yaml`, systemd user unit.
- **Docs :** rewritten README + Turkish README, conventions docs, features, standards, corrected CHANGELOG/TODO, honest verification.
- **Security :** removed tracked build artifacts; no personal paths; `check-leaks`; hooks + CI gitleaks; `plan.md` private; `.env` removed.
- **Removed :** `.env.example`, `wifisentinel.desktop` at root (moved to `launchers/linux/`), tracked `wifisentinel` binary, `.gitignore` Python/Node scaffolding, `cmd/wifisentinel/commands`.

## Unreleased — update check (J1)

- **Update check :** GitHub Releases check once per 24h; only when healthy; never installs; `update`, `version --check`, `update_check_enabled`, `WIFISENTINEL_UPDATE_CHECK_ENABLED`, `WIFISENTINEL_UPDATE_URL` (hidden testing). Failure is silent in daemon; `update` reports why it could not check.
