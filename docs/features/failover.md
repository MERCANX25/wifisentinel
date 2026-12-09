# failover

> **What It Does:** Switches to a safe backup saved network when target is portal-blocked/exhausted/unavailable; returns to primary with hysteresis.  
> **Status:** Experimental  
> **Verification command:** `go test ./internal/flow/ -run Candidate -count=1`

## Invariants
- Never pick `exclude_ssids`, `metered`, `metered_ssids`, currently connected, cooldown, or invisible (if scan known).
- `metered` hotspot never used automatically.
- `failover_enabled` required.
- Failback requires `failback_enabled`, `failover_enabled`, primary `visible`, acceptable RSSI, not cooldown, `failback_stable_polls`, `failback_min_sec`. Failed attempts cooldown primary.
- `max_retries` threshold; no `+2`.

## Selection order
`priority` (user order) → OS `autoconnect-priority` → stable name.

## Settings
`failover_enabled`, `failback_enabled`, `failback_stable_polls`, `failback_min_sec`, `cooldown_sec`, `exclude_ssids`, `metered_ssids`, `priority`.
