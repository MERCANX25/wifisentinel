# TODO — WiFi Sentinel

> **Context Anchor:**
> WiFi Sentinel is a cross-platform Go binary that monitors Wi-Fi connectivity, performs layered (L2/L3/L7) health checks, and provides bounded, careful recovery, captive portal awareness, failover, and priority management. Final deliverable: a verified v0.1.x release with working core, docs, launchers, and public repo; no unverified "done" claims.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions — latest version and other templates live there. -->

---

## Agent and Developer Rules

- **Sequential Execution:** Follow the Active Sprint top-to-bottom; do not branch off into out-of-scope side quests.
- **No Guessing:** Never code on unverified assumptions; route open decisions to `ASK.md` or constraints to `NOTES.md`.
- **Private Notes:** If `docs/NOTES.local.md` exists, read it by full path at session startup (search tools hide gitignored files). When working on a feature, also read `docs/features/<feature>.local.md` by full path if present. Never copy or summarize their contents into tracked files, commits, PRs, or CHANGELOG.
- **Red Lines:** Never run `sudo`, destructive `rm`, unrequested refactors, or `git push` without explicit approval. Use the task runner's `clean` / `remove` targets for cleanup.
- **Archiving Rule:** Remove finished items from `TODO.md` and prepend them to [`docs/TODO.DONE.md`](./TODO.DONE.md) with timestamp and verification summary. Once `TODO.DONE.md` exceeds 15 items, move the oldest entries to `docs/archive/todo.done/YYYY-MM.md`.
- **Verification Rule:** No task is done without running a repeatable `build`, `test`, or `lint` command (exit code 0). In team/PR workflows, **CI is the authoritative proof**; record only the command + short result (not raw log dumps) in `TODO.DONE.md`.
- **Process Inbox First:** If "Developer Quick Inbox" is non-empty at session startup, triage every item before starting other work:
  1. Estimate Urgency and Importance if left blank; if uncertain, open a question in `ASK.md` and leave the item pending.
  2. Move the item to the right section.
  3. Delete the triaged item from the Inbox. This section stays **empty** normally.

---

## 1. Developer Quick Inbox
*Normally empty.*

---

## 2. Active Sprint

Apply order from the review. Each item has verification.

- [x] **1. Hygiene + build:** Remove tracked binary, `.gitignore` (Go artifacts, private files, no placeholders), `-trimpath`, `check-leaks`, hooks + CI, `Makefile`. `go vet` + `go test` + 6-target cross build.
- [x] **2. State machine tests + safety (H1/H2/H3/H4/H10):** Portal-marked networks; new-network grace; JSON `state` helper; failback checks; snapshot/restore.
- [x] **3. Working core:** `internal/cli`, `internal/flow`, `internal/recover`. `run`, `once`, `probe`, `status`, `paths`, `priority`, `settings`, `logs`, `doctor`, `reconnect`, `version`, `help`, `update`. Real daemon with lock + signals + probe + recover + runtime. No 100% CPU loop. No stubs on advertised commands.
- [x] **4. User experience:** Help (aligned, quick start, grouped, per-command examples, real paths, exit codes); read-only no-arg; `settings show/set/preset/init/keys`; `doctor [ok]/[warn]/[fail]` + fix; first-run; F1/F2/F3/F4/F5/F6.
- [x] **5. Platform correctness:** Windows `syscall.ERROR_SHARING_VIOLATION`, cross-vet; Linux SSID vs profile name + gateway per interface + connected state + iw vs nmcli; probe expectations; cancelled radio restore; Windows location permission (conditional + message); macOS reduced mode; `VisibleSSIDs`.
- [x] **6. Simplify:** `internal/logx` single slog + rotate + redact + export + safe SSID; split `internal/state`; `internal/cli`; config field table-ish. 
- [x] **7. Packaging + plugin:** `plugin.yaml`, `.goreleaser.yaml`, `Makefile`, systemd user unit, launchers (Windows `.cmd`, macOS `.command`, Linux `.desktop` + sh). 
- [x] **8. Documentation:** README rewritten (users + devs, safe + private + metered + randomized MAC + SmartScreen/Gatekeeper + unknown-signed), README.tr.md, CHANGELOG honest, conventions docs, features, standards, NOTES, ASK, STRUCTURE.
- [x] **9. Release prep (local only):** `make dist` cross artifacts + checksums + launchers. No remote push/tag/release; see `docs/ASK.md` S1. `make verify`.
- [ ] **10. J1 update check:** CLI part done (`update`, `version --check`, 24h cache, 7 tests). Remaining: daemon-side check (healthy only, once per 24h, `update_check_enabled`, offline silent) wired through `flow.Options.UpdateCheck` + tests.
- [ ] **11. `internal/wifi` parser tests:** `splitTerse`, `parseIWLink`, `parseNetshInterfaces` (EN + TR), `parseDarwinAirport`; fix netsh `"disconnected"` matching `"connected"`.

---

## 3. High Priority

- [ ] **Real-device verification:** Linux verified; Windows/macOS "experimental" until run on real machines. macOS reduced mode; Windows elevated actions.

---

## 4. Backlog

- [ ] `goreleaser check` + `goreleaser release --snapshot` on machine with goreleaser.
- [ ] `staticcheck` + `gocyclo` scans.
- [ ] Additional Windows netsh localization support; WLAN API investigation.
- [ ] More `wifi` parser tests from real Windows/macOS output.
- [ ] Coverage targets (state >=85% where tests permit).

---

## 5. Future Roadmap

- NerveDispatch plugin end-to-end.
- Self-update (only after checksum verification rule implemented).
- More L7 probes; DNS-over-HTTPS checks.
- Web dashboard.

---

## 6. Rejected / Out of Scope

- ~~`modprobe -r`~~ kernel module removal; safety.
- ~~`reboot`~~ outside scope.
- ~~automatic BSSID roaming~~ no.
- ~~automatic `rfkill unblock`~~ requires root; instructions printed only.
- ~~shell for portal helper~~ argv only, no shell injection.
- ~~`.env`~~ no secrets; `.env.example` removed.
- ~~justfile~~ Makefile chosen (V4).
- ~~`docs/standards` removal~~ copied conventions; CI uses `scripts/check.sh`.
