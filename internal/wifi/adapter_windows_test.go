//go:build windows

package wifi

import "testing"

func TestParseNetshInterfaces(t *testing.T) {
	englishInput := `
There is 1 interface on the system:

    Name                   : Wi-Fi
    Description            : Intel(R) Wi-Fi 6 AX201 160MHz
    GUID                   : 11111111-2222-3333-4444-555555555555
    Physical address       : 00:11:22:33:44:55
    State                  : connected
    SSID                   : TestNet
    BSSID                  : aa:bb:cc:dd:ee:ff
    Network type           : Infrastructure
    Radio type             : 802.11ax
    Signal                 : 87%
    Profile                : TestNet

    Hosted network status  : Not available
`

	turkishInput := `
There is 1 interface on the system:

    Ad                     : Wi-Fi
    Durum                  : bağlı
    SSID                   : EvAgi
    BSSID                  : aa:bb:cc:dd:ee:ff
    Sinyal                 : 70%
    Profil                 : EvAgi
`

	tests := []struct {
		name     string
		input    string
		wantLen  int
		wantKeys map[string]string
		absent   []string
	}{
		{
			name:    "english output",
			input:   englishInput,
			wantLen: 1,
			wantKeys: map[string]string{
				"name":    "Wi-Fi",
				"state":   "connected",
				"ssid":    "TestNet",
				"bssid":   "aa:bb:cc:dd:ee:ff",
				"signal":  "87%",
				"profile": "TestNet",
			},
			absent: []string{"description"},
		},
		{
			name:    "turkish output",
			input:   turkishInput,
			wantLen: 1,
			wantKeys: map[string]string{
				"name":    "Wi-Fi",
				"state":   "bağlı",
				"ssid":    "EvAgi",
				"bssid":   "aa:bb:cc:dd:ee:ff",
				"signal":  "70%",
				"profile": "EvAgi",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			blocks := parseNetshInterfaces(tc.input)
			if len(blocks) != tc.wantLen {
				t.Fatalf("parseNetshInterfaces() returned %d blocks, want %d: %#v", len(blocks), tc.wantLen, blocks)
			}
			block := blocks[0]
			for key, want := range tc.wantKeys {
				if got := block[key]; got != want {
					t.Errorf("block[%q] = %q, want %q", key, got, want)
				}
			}
			for _, key := range tc.absent {
				if _, ok := block[key]; ok {
					t.Errorf("block[%q] present, want dropped", key)
				}
			}
		})
	}
}

func TestFirstInterfaceBlock(t *testing.T) {
	twoInterfaces := `
Name : First
State : disconnected

Name : Second
State : connected
SSID : Second
`

	tests := []struct {
		name       string
		input      string
		wantBlocks int // len of parseNetshInterfaces output; -1 skips this check
		wantMapLen int // len of returned map; -1 skips this check
		wantName   string
	}{
		{name: "empty", input: "", wantBlocks: 0, wantMapLen: 0, wantName: ""},
		{name: "disconnected first connected second", input: twoInterfaces, wantBlocks: 2, wantMapLen: -1, wantName: "Second"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantBlocks >= 0 {
				if blocks := parseNetshInterfaces(tc.input); len(blocks) != tc.wantBlocks {
					t.Fatalf("parseNetshInterfaces() returned %d blocks, want %d: %#v", len(blocks), tc.wantBlocks, blocks)
				}
			}
			m := firstInterfaceBlock(tc.input)
			if m == nil {
				t.Fatal("firstInterfaceBlock() returned nil map, want empty non-nil map")
			}
			if tc.wantMapLen >= 0 && len(m) != tc.wantMapLen {
				t.Fatalf("len(firstInterfaceBlock(%q)) = %d, want %d", tc.input, len(m), tc.wantMapLen)
			}
			if got := m["name"]; got != tc.wantName {
				t.Fatalf("firstInterfaceBlock()[name] = %q, want %q", got, tc.wantName)
			}
		})
	}
}

func TestIsConnectedState(t *testing.T) {
	tests := []struct {
		name  string
		state string
		want  bool
	}{
		{name: "connected", state: "connected", want: true},
		{name: "padded mixed case", state: " Connected ", want: true},
		{name: "disconnected", state: "disconnected", want: false},
		{name: "turkish connected", state: "bağlı", want: true},
		{name: "turkish disconnected", state: "bağlantı kesildi", want: false},
		{name: "empty", state: "", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isConnectedState(tc.state); got != tc.want {
				t.Fatalf("isConnectedState(%q) = %v, want %v", tc.state, got, tc.want)
			}
		})
	}
}

func TestParsePercent(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "percent", input: "87%", want: 87},
		{name: "space before percent suffix fails", input: " 5 % ", want: -1},
		{name: "not a number", input: "abc", want: -1},
		{name: "hundred", input: "100%", want: 100},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parsePercent(tc.input); got != tc.want {
				t.Fatalf("parsePercent(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestNormalizeNetshKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{name: "name", key: "name", want: "name"},
		{name: "ad", key: "ad", want: "name"},
		{name: "durum", key: "durum", want: "state"},
		{name: "sinyal", key: "sinyal", want: "signal"},
		{name: "radyo durumu", key: "radyo durumu", want: "radio"},
		{name: "description", key: "description", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeNetshKey(tc.key); got != tc.want {
				t.Fatalf("normalizeNetshKey(%q) = %q, want %q", tc.key, got, tc.want)
			}
		})
	}
}
