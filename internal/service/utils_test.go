package service

import (
	"reflect"
	"testing"

	godbus "github.com/godbus/dbus/v5"

	nm "github.com/thecentinol/tuwi/internal/networkmanager"
)

func TestDetermineSecurityType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		flags uint32
		wpa   uint32
		rsn   uint32
		want  string
	}{
		{name: "WPA3 Network", flags: 0, wpa: 0, rsn: nm.NmApSecMgmtSae, want: "WPA3"},
		{name: "WPA2 Network", flags: 0, wpa: 0, rsn: nm.NmApSecMgmtPsk, want: "WPA2"},
		{name: "WPA Network", flags: 0, wpa: nm.NmApSecMgmtPsk, rsn: 0, want: "WPA"},
		{name: "WPA Enterprise Network", flags: 0, wpa: nm.NmApSecMgmt8021, rsn: 0, want: "WPA-ENT"},
		{name: "WPA2 Enterprise Network", flags: 0, wpa: 0, rsn: nm.NmApSecMgmt8021, want: "WPA2-ENT"},
		{name: "WPA3 Enterprise Network", flags: 0, wpa: 0, rsn: nm.NmApSecMgmtSuiteB192, want: "WPA3-ENT"},
		{name: "OWE Network", flags: 0, wpa: 0, rsn: nm.NmApSecMgmtOwe, want: "OWE"},
		{name: "OWE Transition Network", flags: 0, wpa: 0, rsn: nm.NmApSecMgmtOweTm, want: "OWE-TM"},
		{name: "WPA2_WPA3 Network", flags: 0, wpa: nm.NmApSecMgmtPsk, rsn: nm.NmApSecMgmtSae, want: "WPA2/WPA3"},
		{name: "Open Network with WPS", flags: nm.NmApFlagsWps, wpa: 0, rsn: 0, want: secTypeOpen},
		{name: "Open Network no flags", flags: nm.NmApFlagsNone, wpa: 0, rsn: 0, want: secTypeOpen},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := DetermineSecurityType(tc.flags, tc.wpa, tc.rsn)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func FuzzDetermineSecurityType(f *testing.F) {
	f.Add(uint32(0), uint32(0), uint32(0))
	f.Add(uint32(0), uint32(0), uint32(nm.NmApSecMgmtSae))

	f.Fuzz(func(t *testing.T, flags, wpa, rsn uint32) {
		result := DetermineSecurityType(flags, wpa, rsn)
		if result == "" {
			t.Error("should never return empty string")
		}

		if result == secTypeUnknown {
			t.Logf("unknown combination: flags=%d, wpa=%d, rsn=%d", flags, wpa, rsn)
		}

		if flags == 0 && wpa == 0 && rsn == 0 {
			if result != secTypeOpen {
				t.Errorf("no flags set but got %q, want open", result)
			}
		}
	})
}

func TestFormatSSID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		bytes   []byte
		wantStr string
	}{
		{name: "Hidden Network - nil", bytes: nil, wantStr: ssidHidden},
		{name: "Hidden Network - empty", bytes: []byte{}, wantStr: ssidHidden},
		{name: "Visible Network", bytes: []byte("HomeWifi"), wantStr: "HomeWifi"},

		{name: "Visible 1 character ssid", bytes: []byte{65}, wantStr: "A"},
		{name: "Visible with spacing", bytes: []byte("Home Wifi"), wantStr: "Home Wifi"},
		{name: "Visible special characters 1", bytes: []byte("Café_WiFi"), wantStr: "Café_WiFi"},
		{name: "Visible special characters 2", bytes: []byte("@Café_WiFi"), wantStr: "@Café_WiFi"},
		{name: "Max length SSID", bytes: []byte("12345678901234567890123456789012"), wantStr: "12345678901234567890123456789012"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			gotStr := FormatSSID(tc.bytes)
			if gotStr != tc.wantStr {
				t.Errorf(
					"FormatSSID(%v) = got (%v), want (%v)",
					tc.bytes,
					gotStr,
					tc.wantStr,
				)
			}
		})
	}
}

func TestDetermineFrequency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		hertz uint32
		want  string
	}{
		{name: "Unknown Freq with 0 MHz", hertz: uint32(0), want: secTypeUnknown},
		{name: "Uknown Freq with 9999 MHz", hertz: uint32(9999), want: secTypeUnknown},
		{name: "Uknown Freq with 3999 MHz", hertz: uint32(9999), want: secTypeUnknown},
		{name: "Uknown Freq with 7126 MHz", hertz: uint32(9999), want: secTypeUnknown},

		{name: "2.4GHz Freq lower bound", hertz: uint32(2401), want: freq24GHz},
		{name: "2.4GHz Freq mid range", hertz: uint32(2442), want: freq24GHz},
		{name: "2.4GHz Freq higher bound", hertz: uint32(2495), want: freq24GHz},

		{name: "5GHz Freq lower bound", hertz: uint32(5150), want: freq5GHz},
		{name: "5GHz Freq mid range", hertz: uint32(5500), want: freq5GHz},
		{name: "5GHz Freq higher bound", hertz: uint32(5850), want: freq5GHz},

		{name: "6GHz Freq lower bound", hertz: uint32(5945), want: freq6GHz},
		{name: "6GHz Freq mid range", hertz: uint32(6525), want: freq6GHz},
		{name: "6GHz Freq higher bound", hertz: uint32(7125), want: freq6GHz},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := DetermineFrequency(tc.hertz)
			if result != tc.want {
				t.Errorf("Incorrect frequency band. Got %v, want %v", result, tc.want)
			}
		})
	}
}

func FuzzDetermineFrequency(f *testing.F) {
	f.Add(uint32(2442))
	f.Add(uint32(5500))
	f.Add(uint32(6525))
	f.Add(uint32(0))
	f.Add(uint32(9999))

	f.Fuzz(func(t *testing.T, hertz uint32) {
		result := DetermineFrequency(hertz)

		if result != freq24GHz && result != freq5GHz && result != freq6GHz && result != freqUnknown {
			t.Errorf("invalid string: %s", result)
		}
	})
}

func TestDetermineChannel(t *testing.T) {
	tests := []struct {
		name string
		freq uint32
		want uint32
	}{
		// 2.4 GHz
		{"channel 1", 2412, 1},
		{"channel 6", 2437, 6},
		{"channel 11", 2462, 11},
		{"channel 13", 2472, 13},
		{"channel 14", 2484, 14},

		// 5 GHz
		{"channel 32", 5160, 32},
		{"channel 36", 5180, 36},
		{"channel 40", 5200, 40},
		{"channel 44", 5220, 44},
		{"channel 48", 5240, 48},
		{"channel 149", 5745, 149},
		{"channel 161", 5805, 161},
		{"channel 171", 5855, 171},

		// 6 GHz
		{"6ghz channel 2", 5935, 2},
		{"6ghz channel 1", 5955, 1},
		{"6ghz channel 5", 5975, 5},
		{"6ghz channel 233", 7115, 233},

		// Invalid / unknown
		{"below 2.4ghz", 2400, 0},
		{"between 2.4 and 5ghz", 5000, 0},
		{"between 5 and 6ghz", 5900, 0},
		{"above 6ghz", 7200, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DetermineChannel(tc.freq)
			if got != tc.want {
				t.Errorf("DetermineChannel(%d) = %d, want %d", tc.freq, got, tc.want)
			}
		})
	}
}

func TestDetermineStatus(t *testing.T) {
	tests := []struct {
		name       string
		nearbyBool bool
		activeBool bool
		want       string
	}{
		{"Nearby and Active", true, true, statusConnected},
		{"Active only", false, true, statusConnected},
		{"Nearby only", true, false, statusNearby},
		{"Not nearby or active", false, false, statusUnreachable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DetermineStatus(tc.nearbyBool, tc.activeBool)
			if got != tc.want {
				t.Errorf("DetermineStatus(%v, %v) got: %v, want: %v", tc.nearbyBool, tc.activeBool, got, tc.want)
			}
		})
	}
}

func TestPropertiesToConnectionSettings(t *testing.T) {
	t.Parallel()

	const (
		path    = godbus.ObjectPath("/org/freedesktop/NetworkManager/Settings/1")
		keyType = "type"
		testMac = "AA:BB:CC:DD:EE:FF"
	)

	tests := []struct {
		name       string
		properties nm.PropertiesMap
		want       *nm.ConnectionSettings
		wantErr    bool
	}{
		{
			name:       "empty properties",
			properties: nm.PropertiesMap{},
			want:       nil,
		},
		{
			name: "non wifi connection is filtered out",
			properties: nm.PropertiesMap{
				nm.ConnectionSettingsConnectionBlock: {
					keyType: godbus.MakeVariant("802-3-ethernet"),
				},
			},
			want: nil,
		},
		{
			name: "missing wireless block",
			properties: nm.PropertiesMap{
				nm.ConnectionSettingsConnectionBlock: {
					keyType: godbus.MakeVariant(nm.ConnectionSettingsWirelessBlock),
				},
			},
			wantErr: true,
		},
		{
			name: "minimal wifi connection uses defaults",
			properties: nm.PropertiesMap{
				nm.ConnectionSettingsConnectionBlock: {
					keyType: godbus.MakeVariant(nm.ConnectionSettingsWirelessBlock),
				},
				nm.ConnectionSettingsWirelessBlock: {},
			},
			want: &nm.ConnectionSettings{
				ConnectionPath: path,
				AutoConnect:    true,
				SSID:           "unknown",
			},
		},
		{
			name: "ssid with unexpected type keeps default",
			properties: nm.PropertiesMap{
				nm.ConnectionSettingsConnectionBlock: {
					keyType: godbus.MakeVariant(nm.ConnectionSettingsWirelessBlock),
				},
				nm.ConnectionSettingsWirelessBlock: {
					"ssid": godbus.MakeVariant("not-bytes"),
				},
			},
			want: &nm.ConnectionSettings{
				ConnectionPath: path,
				AutoConnect:    true,
				SSID:           "unknown",
			},
		},
		{
			name: "full wifi connection",
			properties: nm.PropertiesMap{
				nm.ConnectionSettingsConnectionBlock: {
					"type":        godbus.MakeVariant(nm.ConnectionSettingsWirelessBlock),
					"uuid":        godbus.MakeVariant("123e4567-e89b-12d3-a456-426614174000"),
					"autoconnect": godbus.MakeVariant(false),
				},
				nm.ConnectionSettingsWirelessBlock: {
					"ssid":        godbus.MakeVariant([]byte("HomeWifi")),
					"seen-bssids": godbus.MakeVariant([]string{testMac}),
					"mode":        godbus.MakeVariant("infrastructure"),
					"band":        godbus.MakeVariant("bg"),
					"hidden":      godbus.MakeVariant(true),
					"mac-address": godbus.MakeVariant(testMac),
				},
				nm.ConnectionSettingsWirelessSecurityBlock: {
					"key-mgmt":      godbus.MakeVariant("wpa-psk"),
					"auth-alg":      godbus.MakeVariant("open"),
					"proto":         godbus.MakeVariant([]string{"rsn", "wpa"}),
					"psk-flags":     godbus.MakeVariant(uint32(1)),
					"wep-key-flags": godbus.MakeVariant(uint32(2)),
					"wep-key-type":  godbus.MakeVariant(uint32(2)),
					"wps-method":    godbus.MakeVariant(uint32(4)),
				},
			},
			want: &nm.ConnectionSettings{
				ConnectionPath: path,
				UUID:           "123e4567-e89b-12d3-a456-426614174000",
				AutoConnect:    false,
				SSID:           "HomeWifi",
				BSSIDs:         []string{testMac},
				Mode:           "infrastructure",
				Band:           "bg",
				Hidden:         true,
				MacAddress:     testMac,
				KeyMgmt:        "wpa-psk",
				AuthAlg:        "open",
				Proto:          []string{"rsn", "wpa"},
				PskFlags:       1,
				WepKeyFlags:    2,
				WepKeyType:     nm.WepKeyType(2),
				WpsMethod:      nm.WpsMethod(4),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := propertiesToConnectionSettings(path, tc.properties)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
