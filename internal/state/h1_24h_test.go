package state

import (
	"testing"
	"time"

	"github.com/Mefamex/wifisentinel/internal/config"
)

func TestH1PortalMarked24h(t *testing.T) {
	cfg := config.Default()
	cfg.PortalSSIDs = []string{"PortalNet"}
	cfg.CooldownSec = 300
	m := New(cfg)
	at := time.Unix(0, 0)
	m.Observe(healthyObs("PortalNet", at))
	var disruptive, renew int
	step := 15 * time.Second
	for cur := at.Add(step); cur.Before(at.Add(24 * time.Hour)); cur = cur.Add(step) {
		d := m.Observe(deadObs("PortalNet", cur))
		for _, a := range d.Actions {
			switch a.Kind {
			case ActionConnect, ActionDisconnectConnect, ActionReconnectDevice, ActionCycleRadio, ActionFailover:
				disruptive++
			case ActionRenewDHCP:
				renew++
			}
		}
	}
	if disruptive != 0 {
		t.Fatalf("disruptive actions on portal-marked network: %d", disruptive)
	}
	// one renew_dhcp per cooldown window across 24h
	maxRenew := int((24*time.Hour)/(time.Duration(cfg.CooldownSec)*time.Second)) + 1
	if renew > maxRenew {
		t.Fatalf("renew_dhcp too many: %d > %d", renew, maxRenew)
	}
	if renew > 1 { // at most one per cooldown window; >1 total across 24h fine
		_ = renew
	}
}
