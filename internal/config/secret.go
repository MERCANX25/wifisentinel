package config

import (
	"log/slog"
)

// Secret wraps sensitive values so they never leak into structured logs.
// LogValue always returns "***"; use Reveal only where the raw value is
// strictly required (never for logging).
type Secret string

// LogValue implements slog.LogValuer.
func (s Secret) LogValue() slog.Value { return slog.StringValue("***") }

// String implements fmt.Stringer.
func (s Secret) String() string { return "***" }

// GoString protects %#v formatting.
func (s Secret) GoString() string { return "***" }

// Reveal returns the raw secret value.
func (s Secret) Reveal() string { return string(s) }

// IsSet reports whether a non-empty secret is configured.
func (s Secret) IsSet() bool { return len(s) > 0 }
