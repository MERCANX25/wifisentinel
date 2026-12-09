//go:build darwin

package wifi

import "testing"

func TestParseDarwinAirport(t *testing.T) {
	airportOutput := `     agrCtlRSSI: -55
     agrExtRSSI: 0
          state: running
            BSSID: aa:bb:cc:dd:ee:ff
             SSID: TestNet`

	tests := []struct {
		name  string
		input string
		want  LinkStatus
	}{
		{
			name:  "airport output",
			input: airportOutput,
			want: LinkStatus{
				BSSID: "aa:bb:cc:dd:ee:ff",
			},
		},
		{
			name:  "signal noise",
			input: "Signal / Noise: -58 dBm / -92 dBm",
			want: LinkStatus{
				RSSIDBM: -58,
			},
		},
		{
			name:  "empty",
			input: "",
			want:  LinkStatus{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var st LinkStatus
			parseDarwinAirport(tc.input, &st)
			if st != tc.want {
				t.Fatalf("parseDarwinAirport() = %+v, want %+v", st, tc.want)
			}
		})
	}
}
