package state

import (
	"encoding/json"
	"strings"
)

// HelperStatus is the optional captive portal helper report.
type HelperStatus string

const (
	HelperUnknown           HelperStatus = ""
	HelperLoginInProgress   HelperStatus = "login_in_progress"
	HelperPortalLoginNeeded HelperStatus = "portal_login_needed"
	HelperCaptchaRequired   HelperStatus = "captcha_required"
	HelperLoginFailed       HelperStatus = "login_failed"
	HelperConnected         HelperStatus = "connected"
	HelperDisconnected      HelperStatus = "disconnected"
)

// helperAliases maps helper state names (including GSBwifi-alive extensions)
// onto HelperStatus. Only the JSON "state" field is read.
var helperAliases = map[string]HelperStatus{
	"login_in_progress":           HelperLoginInProgress,
	"portal_login_needed":         HelperPortalLoginNeeded,
	"captcha_required":            HelperCaptchaRequired,
	"login_failed":                HelperLoginFailed,
	"portal_rejected_credentials": HelperLoginFailed,
	"locked":                      HelperLoginFailed,
	"connected":                   HelperConnected,
	"disconnected":                HelperDisconnected,
}

// ParseHelperStatus extracts only the "state" field of a JSON helper report.
// Non-JSON output or missing/unknown states return HelperUnknown; substring
// matching inside other fields (e.g. last_error) is intentionally not used.
func ParseHelperStatus(raw string) HelperStatus {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return HelperUnknown
	}
	var payload struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return HelperUnknown
	}
	name := strings.ToLower(strings.TrimSpace(payload.State))
	if name == "" {
		return HelperUnknown
	}
	if status, ok := helperAliases[name]; ok {
		return status
	}
	return HelperUnknown
}
