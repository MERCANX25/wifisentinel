package flow

import (
	"testing"
	"time"

	"github.com/Mefamex/wifisentinel/internal/config"
	"github.com/Mefamex/wifisentinel/internal/wifi"
)

func TestSelectCandidateFiltersAndOrders(t *testing.T) {
	cfg := config.Default()
	cfg.ExcludeSSIDs = []string{"Excluded"}
	cfg.MeteredSSIDs = []string{"Metered"}
	cfg.Priority = []string{"Free"}
	at := time.Unix(0, 0)
	profiles := []wifi.SavedProfile{
		{SSID: "Excluded", Priority: 100},
		{SSID: "Metered", Priority: 90, Metered: true},
		{SSID: "Cooldown", Priority: 80},
		{SSID: "Free", Priority: 10},
		{SSID: "Free"},
	}
	cooldowns := map[string]time.Time{"Cooldown": at.Add(time.Hour)}
	got := SelectCandidate(profiles, cfg, cooldowns, "Current", at, nil)
	if got == nil || got.SSID != "Free" {
		t.Fatalf("want Free got %+v", got)
	}
	// duplicate removal
}

func TestSelectCandidateVisibilityFilter(t *testing.T) {
	cfg := config.Default()
	at := time.Unix(0, 0)
	profiles := []wifi.SavedProfile{{SSID: "A"}, {SSID: "B"}}
	if got := SelectCandidate(profiles, cfg, nil, "", at, []string{"B"}); got == nil || got.SSID != "B" {
		t.Fatalf("want B got %+v", got)
	}
	if got := SelectCandidate(profiles, cfg, nil, "", at, []string{"C"}); got != nil {
		t.Fatalf("want none got %+v", got)
	}
	if got := SelectCandidate(profiles, cfg, nil, "", at, nil); got == nil {
		t.Fatalf("nil visible should not filter")
	}
}

func TestSelectCandidateMeteredFromConfigList(t *testing.T) {
	cfg := config.Default()
	cfg.MeteredSSIDs = []string{"hotspot"}
	at := time.Unix(0, 0)
	profiles := []wifi.SavedProfile{{SSID: "hotspot"}}
	if got := SelectCandidate(profiles, cfg, nil, "", at, nil); got != nil {
		t.Fatalf("metered not skipped: %+v", got)
	}
}

func TestSelectCandidatePriorityListRanking(t *testing.T) {
	cfg := config.Default()
	cfg.Priority = []string{"Second", "First"}
	at := time.Unix(0, 0)
	profiles := []wifi.SavedProfile{{SSID: "First"}, {SSID: "Second"}}
	got := SelectCandidate(profiles, cfg, nil, "", at, nil)
	if got == nil || got.SSID != "Second" {
		t.Fatalf("priority list should win; got %+v", got)
	}
}
