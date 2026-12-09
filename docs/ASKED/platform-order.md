# platform-order

> **Active Decision (2026-12-09):** Linux verified; Windows/macOS experimental; no remote changes.  
> **Scope / Impact:** `plugin.yaml` `platforms:`; README platform claims; release packaging.  
> **Status:** Pending developer approval.

## History (newest first)

### [2026-12-09] — Platform order + verification scope
- **Question:** Which platforms to support first? Linux only vs all three from v0.1?
- **Options:** A: Linux only. B: all three experimental. C: all three full.
- **Decision (applied assumption, pending approval):** Cross-compile all three; only Linux verified; `plugin.yaml platforms: [linux]`. Windows/macOS experimental.
- **Rationale:** Cross-platform code exists; no real-device verification on Windows/macOS; honesty.
- **Raw Answer:** "(pending Mefamex)" (source: instructions say apply assumptions + log pending; feedback rejects unverified "developer approved".)
- **Decided By:** Agent (autonomy; pending approval)
- **Status:** Active

### [Superseded] — Platform order decision (previously incorrectly marked approved)
- **Status:** Superseded — changed by 2026-12-09 review correction. Prior entry claimed "Agent (developer approved)" + "Raw Answer: Option A from agent recommendation" without verified answer. Corrected to Pending.
