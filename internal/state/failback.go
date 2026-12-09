package state

import (
	"strings"
	"time"
)

// shouldFailback implements hysteresis for returning to the preferred network.
// It never disrupts a working backup connection unless:
//   - failover and failback are both enabled,
//   - the preferred network is currently visible in the last scan,
//   - its signal is acceptable,
//   - it is not in cooldown,
//   - enough consecutive healthy polls have elapsed on the backup,
//   - the minimum wait since the last failback/failover has passed.
func (m *Machine) shouldFailback(obs Observation, at time.Time, current string) (Decision, bool) {
	primary := m.cfg.SSID
	if primary == "" || current == "" || strings.EqualFold(current, primary) {
		return Decision{}, false
	}
	if !m.cfg.FailoverEnabled || !m.cfg.FailbackEnabled {
		return Decision{}, false
	}
	if !m.cooldownExpired(primary, at) {
		return Decision{}, false
	}
	if m.consecutiveOK < m.cfg.FailbackStablePolls {
		return Decision{}, false
	}
	if !m.lastFailback.IsZero() && at.Sub(m.lastFailback) < m.cfg.FailbackMin() {
		return Decision{}, false
	}
	if obs.Visible != nil {
		if !containsFold(obs.Visible, primary) {
			return Decision{}, false
		}
	} else {
		// Cannot verify visibility -> do not disrupt a working backup.
		return Decision{}, false
	}
	// Signal check when known. If RSSI is unavailable we cannot confirm it.
	rssi := obs.RSSIDBM
	if rssi == 0 || rssi <= m.cfg.RSSIWarnDBM {
		return Decision{}, false
	}

	m.lastFailback = at
	m.consecutiveOK = 0
	m.state = Recovering
	return m.decide(Recovering, "info", "returning to preferred network", m.cfg.Interval(), "failback",
		Action{Kind: ActionConnect, SSID: primary, Reason: "failback to preferred network"}), true
}

// NoteRecoverFailure adds a cooldown after a failed recovery attempt.
func (m *Machine) NoteRecoverFailure(ssid string, at time.Time) {
	if ssid == "" {
		ssid = m.cfg.Target(m.lastSSID)
	}
	m.addCooldown(ssid, at)
}
