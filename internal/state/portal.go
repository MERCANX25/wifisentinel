package state

import (
	"strings"
	"time"

	"github.com/Mefamex/wifisentinel/internal/probe"
)

// markPortal records that this network presented a captive portal recently.
func (m *Machine) markPortal(ssid string, at time.Time) {
	if ssid == "" {
		return
	}
	m.portalNetworks[ssid] = at
}

// isPortalNetwork reports whether ssid was seen with a portal in the last 24h
// or is listed in the portal_ssids setting.
func (m *Machine) isPortalNetwork(ssid string, at time.Time) bool {
	if ssid == "" {
		return false
	}
	for _, p := range m.cfg.PortalSSIDs {
		if strings.EqualFold(strings.TrimSpace(p), ssid) {
			return true
		}
	}
	if seen, ok := m.portalNetworks[ssid]; ok {
		if at.Sub(seen) < 24*time.Hour {
			return true
		}
		delete(m.portalNetworks, ssid)
	}
	// Case-insensitive match for auto-learned entries.
	for k, v := range m.portalNetworks {
		if strings.EqualFold(k, ssid) {
			if at.Sub(v) < 24*time.Hour {
				return true
			}
			delete(m.portalNetworks, k)
		}
	}
	return false
}

// onPortal handles captive portal observations. A portal network never
// receives disconnect/connect/radio recovery; waiting and at most one
// renew_dhcp per cooldown period are the only options.
func (m *Machine) onPortal(obs Observation, at time.Time, current string) (Decision, bool) {
	if obs.L7 != probe.KindPortal {
		return Decision{}, false
	}
	ssid := current
	if ssid == "" {
		ssid = m.cfg.Target(current)
	}
	m.markPortal(ssid, at)

	target := m.cfg.Target(current)
	if target == "" {
		target = ssid
	}

	if m.cooldownUntilActive(target, at) {
		m.state = PortalBlocked
		return m.decide(PortalBlocked, "warn", "portal network in cooldown", m.cooldownWait(), ""), true
	}

	if m.state == PortalBlocked {
		if m.cfg.FailoverEnabled && obs.Candidate != nil {
			m.state = Failover
			return m.decide(Failover, "warn", "portal still blocked; trying backup network", m.cfg.Interval(), "failover",
				Action{Kind: ActionFailover, SSID: obs.Candidate.SSID, Reason: "captive portal blocked"}), true
		}
		return m.decide(PortalBlocked, "warn", "captive portal requires manual login; automatic recovery is paused", m.cooldownWait(), ""), true
	}

	if m.state != PortalGrace {
		// Newly discovered portal; start grace. (new-network grace may have
		// already created a portalUntil; keep whichever is later.)
		if !at.Before(m.portalUntil) {
			m.portalUntil = at.Add(m.cfg.PortalGrace())
			m.portalExtended = 0
		}
		m.state = PortalGrace
		return m.decide(PortalGrace, "info", "captive portal detected; waiting for login", m.cfg.Interval(), ""), true
	}

	m.applyHelperExtension(at, obs.Helper)

	// Helper says login done: re-probe immediately.
	if obs.Helper == HelperConnected {
		m.portalUntil = at
		m.state = PortalGrace
		return m.decide(PortalGrace, "info", "helper reports login done; re-checking", 0, ""), true
	}
	// Helper says login failed/captcha: stop waiting.
	if obs.Helper == HelperCaptchaRequired || obs.Helper == HelperLoginFailed {
		m.portalUntil = at
	}

	if at.Before(m.portalUntil) {
		remaining := m.PortalRemaining(at)
		wait := m.cfg.Interval()
		if remaining > 0 && remaining < wait {
			wait = remaining
		}
		return m.decide(PortalGrace, "info", "waiting for portal login", wait, ""), true
	}

	m.addCooldown(target, at)
	m.lastRecovery = "portal_blocked"
	if m.cfg.FailoverEnabled && obs.Candidate != nil {
		m.state = Failover
		return m.decide(Failover, "warn", "portal grace expired; trying backup network", m.cfg.Interval(), "failover",
			Action{Kind: ActionFailover, SSID: obs.Candidate.SSID, Reason: "portal grace expired"}), true
	}
	m.state = PortalBlocked
	return m.decide(PortalBlocked, "warn", "portal grace expired; network blocked for one cooldown period", m.cooldownWait(), "portal_blocked"), true
}

func (m *Machine) applyHelperExtension(at time.Time, helper HelperStatus) {
	switch helper {
	case HelperLoginInProgress, HelperPortalLoginNeeded:
		grace := m.cfg.PortalGrace()
		if m.portalExtended < 3 && m.portalUntil.Sub(at) < grace/2 {
			m.portalUntil = at.Add(grace / 2)
			m.portalExtended++
		}
	case HelperCaptchaRequired, HelperLoginFailed:
		m.portalUntil = at
	}
}

func (m *Machine) cooldownUntilActive(ssid string, at time.Time) bool {
	_, cooling := m.cooldownUntil(ssid, at)
	return cooling
}
