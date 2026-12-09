package logx

import "testing"

func TestSafeSSIDEmptyStaysEmpty(t *testing.T) {
	if got := SafeSSID(""); got != "" {
		t.Fatalf(`SafeSSID("") = %q, want ""`, got)
	}
	if got := SafeSSID("Home"); got != `"Home"` {
		t.Fatalf(`SafeSSID("Home") = %q, want "\"Home\""`, got)
	}
}
