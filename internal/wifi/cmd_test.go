package wifi

import (
	"reflect"
	"testing"
)

func TestSplitTerse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "simple colons",
			input: "a:b:c",
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "escaped colon",
			input: "Home\\:Net:wlan0",
			want:  []string{"Home:Net", "wlan0"},
		},
		{
			name:  "multiple escaped colons",
			input: "aa\\:bb\\:cc:yes",
			want:  []string{"aa:bb:cc", "yes"},
		},
		{
			name:  "empty string",
			input: "",
			want:  []string{""},
		},
		{
			name:  "trailing colon",
			input: "x:",
			want:  []string{"x", ""},
		},
		{
			name:  "escaped backslash",
			input: "back\\\\slash:1",
			want:  []string{"back\\slash", "1"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := splitTerse(tc.input)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("splitTerse(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestTailLine(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "multiple lines trailing newline", input: "a\nb\nc\n", want: "c"},
		{name: "single line", input: "only", want: "only"},
		{name: "empty", input: "", want: ""},
		{name: "trim space and blank lines", input: "  x \n\n", want: "x"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tailLine(tc.input); got != tc.want {
				t.Fatalf("tailLine(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestApproxDBMFromPercent(t *testing.T) {
	tests := []struct {
		name    string
		percent int
		want    int
	}{
		{name: "zero", percent: 0, want: -100},
		{name: "full", percent: 100, want: -50},
		{name: "half", percent: 50, want: -75},
		{name: "negative clamped", percent: -5, want: -100},
		{name: "over 100 clamped", percent: 150, want: -50},
		{name: "integer division", percent: 99, want: -51},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ApproxDBMFromPercent(tc.percent); got != tc.want {
				t.Fatalf("ApproxDBMFromPercent(%d) = %d, want %d", tc.percent, got, tc.want)
			}
		})
	}
}
