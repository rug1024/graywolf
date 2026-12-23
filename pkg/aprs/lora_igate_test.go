package aprs

import "testing"

func TestIsLoRaIGate(t *testing.T) {
	for _, tt := range []struct {
		name, tocall, comment string
		want                  bool
	}{
		{"Ricardo iGate", "APLRG1", "433.775 MHz", true},
		{"LoRAIGate", "APLDG1", "", true},
		{"RPi iGate", "APLHB9", "", true},
		{"case and SSID", " aplrg1-2 ", "", true},
		{"legacy self-description", "", "LoRa iGATE & Digi, Info: example.org", true},
		{"generic software self-description", "APGRWO", " LoRa APRS i-Gate Ruhrgebiet", true},
		{"shared gateway/digi self-description", "APLG01", "LoRa iGATE & Digi", true},
		{"shared gateway/digi unknown role", "APLG01", "433.775 MHz", false},
		{"ambiguous tracker/iGate unknown role", "APLER1", "LoRa", false},
		{"tracker", "APLRT1", "LoRa Tracker", false},
		{"tracker misleading comment", "APLRT1", "LoRa iGate test", false},
		{"OE5BPA tracker", "APLT00", "", false},
		{"generic LoRa board", "APLZA1", "LoRa", false},
		{"pure LoRa digipeater", "APLDL1", "LoRa Digi", false},
		{"generic VHF iGate", "APMI06", "WX3in1", false},
		{"hop mention", "APRS", "heard via LoRa iGate TEST-10", false},
		{"firmware URL mention", "APRS", "https://github.com/lora-aprs/LoRa_APRS_iGate", false},
		{"generic software", "APGRWO", "Graywolf LoRa APRS", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsLoRaIGate(tt.tocall, tt.comment); got != tt.want {
				t.Fatalf("IsLoRaIGate(%q, %q) = %v, want %v", tt.tocall, tt.comment, got, tt.want)
			}
		})
	}
}
