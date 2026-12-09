package config

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// Cmd is an argument vector (no shell). A scalar YAML/ENV value is split on
// whitespace for convenience but is never passed to a shell.
type Cmd []string

// UnmarshalYAML accepts either a list of arguments or a scalar string.
func (c *Cmd) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.SequenceNode:
		var args []string
		if err := node.Decode(&args); err != nil {
			return err
		}
		*c = args
		return nil
	case yaml.ScalarNode:
		var s string
		if err := node.Decode(&s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*c = nil
			return nil
		}
		*c = strings.Fields(s)
		return nil
	default:
		return node.Decode(&[]string{})
	}
}

// Empty reports whether no command is configured.
func (c Cmd) Empty() bool { return len(c) == 0 }
