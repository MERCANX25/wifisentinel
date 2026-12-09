# log-export

> **What It Does:** Builds a redacted support bundle from current + rotated logs; shows preview; requires `--yes`.  
> **Status:** Active  
> **Verification command:** `go test ./internal/logx/ -count=1`

## Invariants
- `standard`: SSID pseudonymized `ssid_<4hex>` with per-export random salt; BSSID/MAC masked; IPv4/IPv6 masked; host/user masked; secrets `***`.
- `strict`: all network names, interface names, local paths `***`; 
- `SafeSSID` for any SSID-originated log/JSON output; invalid UTF-8 + controls escaped; truncation.
- Never put raw SSIDs, passwords, tokens, API keys, `.env`, `config.yaml`, `docs/NOTES.local.md` in output.

## Settings
`log_max_bytes`, `log_path`, `log_level`, `log_json`. `WIFISENTINEL_LOG_*`.

## Command
`wifisentinel logs export [--level standard|strict] [--yes] [--out path]`. Preview + confirmation without `--yes`. Hidden `logs --export`, `--redact-level`.
