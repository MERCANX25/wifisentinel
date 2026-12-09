package logx

import (
	"log/slog"
	"strings"
	"unicode/utf8"
)

// SSIDMaxBytes mirrors the 802.11 network-name size limit.
const SSIDMaxBytes = 32

// SSID is an SSID-like string that always logs safely. SSIDs may contain any
// bytes except a zero-length name; they can contain control characters,
// ANSI escapes, invalid UTF-8 or text resembling instructions. Before such a
// value reaches a log file or an agent, it must pass through SafeSSID.
type SSID string

// LogValue implements slog.LogValuer.
func (s SSID) LogValue() slog.Value { return slog.StringValue(SafeSSID(string(s))) }

// SafeSSID returns a single-line, UTF-8 safe, bounded, quoted rendering.
// Bytes that cannot appear in a log line are shown as \xNN. The input is
// truncated to 32 bytes on a rune boundary.
func SafeSSID(s string) string {
	if s == "" {
		// No network: keep it empty so JSON consumers do not see a literal `""` (#3).
		return ""
	}
	trimmed := truncateRuneSafe(s, SSIDMaxBytes)
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(trimmed); {
		c := trimmed[i]
		if c < utf8.RuneSelf {
			i++
			switch c {
			case '"':
				b.WriteString(`\"`)
			case '\\':
				b.WriteString(`\\`)
			case '\n':
				b.WriteString(`\x0a`)
			case '\r':
				b.WriteString(`\x0d`)
			case '\t':
				b.WriteString(`\x09`)
			default:
				if c < 0x20 || c == 0x7f {
					const hex = "0123456789abcdef"
					b.WriteString(`\x`)
					b.WriteByte(hex[c>>4])
					b.WriteByte(hex[c&0x0f])
				} else {
					b.WriteByte(c)
				}
			}
			continue
		}
		r, size := utf8.DecodeRuneInString(trimmed[i:])
		if r == utf8.RuneError && size == 1 {
			const hex = "0123456789abcdef"
			b.WriteString(`\x`)
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
			i++
			continue
		}
		b.WriteString(trimmed[i : i+size])
		i += size
	}
	b.WriteByte('"')
	return b.String()
}

func truncateRuneSafe(s string, max int) string {
	if len(s) <= max {
		return s
	}
	end := max
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}
