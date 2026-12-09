package buildinfo

import "testing"

func TestCleanModuleVersion(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"v0.1.1", "0.1.1", true},
		{"v1.2.3", "1.2.3", true},
		{"(devel)", "", false},
		{"", "", false},
		{"v0.1.2-0.20261209154253-3616f90abcde", "", false},
		{"v0.1.1+dirty", "", false},
		{"v1.2", "", false},
	}
	for _, tc := range tests {
		got, ok := cleanModuleVersion(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("cleanModuleVersion(%q) = %q,%v want %q,%v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
