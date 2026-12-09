//go:build linux

package wifi

import "testing"

func TestParseIWLink(t *testing.T) {
	connectedInput := `Connected to aa:bb:cc:dd:ee:ff (on wlan0)
SSID: TestNet
freq: 5180
RX: 123 bytes (4 packets)
signal: -61 dBm
rx bitrate: 433.3 MBit/s`

	badSignalInput := `Connected to aa:bb:cc:dd:ee:ff (on wlan0)
SSID: TestNet
freq: 5180
RX: 123 bytes (4 packets)
signal: n/a dBm
rx bitrate: 433.3 MBit/s`

	ssidSpacesInput := `Connected to aa:bb:cc:dd:ee:ff (on wlan0)
SSID: My Home Wifi`

	tests := []struct {
		name  string
		input string
		want  LinkStatus
	}{
		{
			name:  "connected",
			input: connectedInput,
			want: LinkStatus{
				Connected: true,
				SSID:      "TestNet",
				RSSIDBM:   -61,
				BSSID:     "aa:bb:cc:dd:ee:ff (on wlan0)",
			},
		},
		{
			name:  "not connected",
			input: "Not connected.\n",
			want:  LinkStatus{},
		},
		{
			name:  "bad signal",
			input: badSignalInput,
			want: LinkStatus{
				Connected: true,
				SSID:      "TestNet",
				BSSID:     "aa:bb:cc:dd:ee:ff (on wlan0)",
			},
		},
		{
			name:  "ssid with spaces",
			input: ssidSpacesInput,
			want: LinkStatus{
				Connected: true,
				SSID:      "My Home Wifi",
				BSSID:     "aa:bb:cc:dd:ee:ff (on wlan0)",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var st LinkStatus
			parseIWLink(tc.input, &st)
			if st != tc.want {
				t.Fatalf("parseIWLink() = %+v, want %+v", st, tc.want)
			}
		})
	}
}
