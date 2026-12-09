# ASK — Open Questions and Decision Queue

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions -->

## 1. Blocking Questions (Awaiting Developer Input)

### S1 - Public geçmiş ve release nasıl temizlensin?
- **Context:** Public `v0.1.0` tag + release; `plan.md` in original tag; original tracked binary with personal paths. Current `main` rewritten locally; no remote changes.
- **Option A:** Squash history to one clean commit, force push, delete `v0.1.0` tag+release, publish `v0.1.1` (or re-create `v0.1.0`). **Recommended.**
- **Option B:** Keep history; `git rm --cached` + filter `plan.md` + binary; delete remote tag+release.
- **Option C:** Temporarily private; publish when ready.
- **Findings (B2):** "Gizli dosyayı amend ile çıkardıysan etiketleri de kontrol et." `git tag --contains <eski-commit>`. Remote check: `git ls-remote origin | grep 2b45be7` empty.
- **Ready commands (NOT run):**
  ```bash
  gh release delete v0.1.0 --yes
  git push --delete origin v0.1.0
  git push origin main --force-with-lease
  git tag -a v0.1.1 -m "v0.1.1"
  git push origin v0.1.1
  ```
- **Developer Answer:** A (Mefamex, 2026-12-09) - done by orchestrator: release+tag deleted, history squashed, force pushed, v0.1.1 published.

### S2 - v0.1.0 release'i şimdilik ne olsun?
- **Option A:** Delete (see S1). **Recommendation:** A + `v0.1.1`, or B interim.
- **Option B:** Mark pre-release + "not ready; see Unreleased".
- **Option C:** Leave it, publish `v0.1.1`.
- **Developer Answer:** A (Mefamex, 2026-12-09) - deleted.

### S3 - failover varsayılanı?
- **A:** `failover_enabled: false` (V2). **Recommendation.** safeguards implemented; opt-in.
- **B:** `true`.
- **Developer Answer:** A (Mefamex, 2026-12-09).

### S4 - Windows/macOS v0.1'de yayınlansın mı?
- **A:** Linux only. 
- **B:** All three; Windows/macOS **experimental** (V3). **Recommendation.** cross-build; real-device verification pending. `plugin.yaml platforms: [linux]`.
- **C:** All three, full.
- **Developer Answer:** B (Mefamex, 2026-12-09).

### S5 - Görev koşturucu? 
- **A:** Makefile (V4). **Recommendation.**
- **B:** justfile.
- **Developer Answer:** A - Makefile (Mefamex, 2026-12-09).

### S6 - Argümansız çalıştırma?
- **A:** Read-only summary + hint + Enter-pause on double-click (V6). **Recommendation.**
- **B:** Start `run`.
- **Developer Answer:** A (Mefamex, 2026-12-09).

---

## 2. My Own Decision (Autonomous Choices — Pending Approval)

Decisions applied per instructions; not yet approved/rejected.

| Date | Topic | Chosen | Rationale | Developer Approval |
| :--- | :--- | :--- | :--- | :--- |
| 2026-12-09 | V1 remote ops | No push/tag/release delete/force; prepare commands | Needs approval | Pending |
| 2026-12-09 | V2 failover default | `failover_enabled: false`; `travel` preset opt-in + metered/excluded/cooldown | Safety | Pending |
| 2026-12-09 | V3 platform order | Linux verified; Windows/macOS experimental; `plugin.yaml platforms: [linux]`; `docs/ASKED/platform-order.md` Pending; earlier "developer approved" unverified | Honest status | Pending |
| 2026-12-09 | V4 task runner | Makefile only | Simplicity | Pending |
| 2026-12-09 | V5 CLI | `run/once/probe/status/paths/priority/settings/logs/doctor/reconnect/version/help/open/update`; `settings show|set|preset|init|keys`; `logs export`; hidden aliases `--daemon --once --probe --current --version -v --help -h logs--export settings--edit key=value settings--preset settings--show`; `--level` + `--redact-level` | One mental model | Pending |
| 2026-12-09 | V6 no-args | Read-only summary + hint + pause; launchers call `run` | No network touch | Pending |
| 2026-12-09 | V7 language | English CLI/docs + `README.tr.md`; Turkish `Kapatmak için Enter` in macOS launcher per review | Public + user | Pending |
| 2026-12-09 | V8 max_retries | Keep name; semantic same-network L7 recovery; `+2` removed; failover threshold `max_retries`; Bash→Go map; probe count corrected to 4 (3 in example) | Consistency | Pending |
| 2026-12-09 | V9 .env | `.env.example` removed; no `.env`; no secrets | No secrets | Pending |
| 2026-12-09 | V10 NerveDispatch | `plugin.yaml` + `status` + `paths` + actions; HTTP endpoints NerveDispatch's | Scope | Pending |
| 2026-12-09 | V11 portal | Portal-marked: no `connect`/`disconnect_connect`/`reconnect_device`/`cycle_radio`/`disconnect`; at most one `renew_dhcp` per cooldown; failover to *other* network only if enabled + candidate + source-portal rules; waiting otherwise | H1 safety | Pending |
| 2026-12-09 | V12 refactor | Drop `cmd/wifisentinel/commands/`; `internal/cli`; keep + simplify `internal/logx` + `logger_test.go` | Modularity | Pending |
| 2026-12-09 | Naming E3 | "WiFi Sentinel"; `wifisentinel`; `github.com/Mefamex/wifisentinel`; clone URL lowercase; `adaptor`→`adapter`; UA `wifisentinel/<version>`; `WIFISENTINEL_*`; local dir `wifiSentinel` | Consistency | Pending |
| 2026-12-09 | Logx D3 | `logx.New`→`*slog.Logger`+`io.Closer`; no `Logger.Log`/`LogWithFields`; `LevelVar`; single `Tail`; `Redactor` | Simplify | Pending |
| 2026-12-09 | SafeSSID H8 | escape+truncate+quote; `slog.LogValuer`; safe `status`; `untrusted_fields`; invalid UTF-8 + controls escaped; export per-export salt; no raw SSID without SafeSSID | Injection + privacy | Pending |
| 2026-12-09 | Helper H3 | argv list; no shell; `exec.CommandContext` 5s; 64 KiB; JSON `state`; `connected` re-probe; `disconnected` unknown; GSB `locked`,`portal_rejected_credentials`,`login_failed`,`captcha_required`,`portal_login_needed`,`login_in_progress`,`connected`,`disconnected`; no substring; only portal states; throttled | Safety + compat | Pending |
| 2026-12-09 | Failback H4 | require failover+failback + visible + good RSSI + not cooldown + stable + min wait + not user-stuck; failed attempt cooldown primary | Protect backup | Pending |
| 2026-12-09 | Candidate H5 | `SelectCandidate`; exclude current + excluded + metered + `metered_ssids` + cooldown + invisible (if known); rank `priority`+OS+name | Hotspot safety | Pending |
| 2026-12-09 | Portal H1 + rate | `portalNetworks` 24h; `portal_ssids`; `max_actions_per_hour`=6; `max_radio_cycles_per_hour`=2; slow retry doubling cap 4h; reminders 10m; cooldown checks everywhere | No loops | Pending |
| 2026-12-09 | Persistence H10 | `runtime.json` contract + `machine.json`; cooldowns + portal + slow retry + counters | Restart safe | Pending |
| 2026-12-09 | J1 update | check-only; 24h; healthy-only; `update_check_enabled`; silent failure; `update`,`version --check`; no self-update; future self-update requires SHA-256 vs `checksums.txt` over HTTPS before touching; recorded in NOTES | Freshness | Pending |

---

## 3. Deferred

- **Windows netsh localization** — English+Turkish; consider WLAN API.
- **macOS SSID reading** — reduced L3/L7 mode; full needs signed app + location.
- **Goreleaser** — written; `goreleaser check` + snapshot when installed.

---

## 4. Decided Gate

- **platform-order:** Linux verified; Windows/macOS experimental; no remote without approval → `docs/ASKED/platform-order.md`
- **cli-naming:** `run` + hidden aliases → `docs/ASKED/cli-naming.md` (if created)
- **portal-safety:** no disruptive portal recovery; renew_dhcp <=1/cooldown → `docs/ASKED/portal-safety.md` (if created)
- **log-safety:** SafeSSID + redaction + untrusted + no secrets → `docs/ASKED/log-safety.md` (if created)
- **update-check:** check-only; 24h; checksum future rule → `docs/ASKED/update-check.md` (if created)
