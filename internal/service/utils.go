package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	godbus "github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"

	nm "github.com/thecentinol/tuwi/internal/networkmanager"
)

const (
	secTypeOpen    = "open"
	secTypeUnknown = "unknown"

	ssidHidden = "<hidden>"

	freq24GHz   = "2.4GHz"
	freq5GHz    = "5GHz"
	freq6GHz    = "6GHz"
	freqUnknown = "unknown" //nolint:goconst

	statusConnected   = "Connected"
	statusNearby      = "Nearby"
	statusUnreachable = "Unreachable"
)

func DetermineSecurityType(flags, wpaFlags, rsnFlags uint32) string {
	var secType string
	switch {
	case rsnFlags&nm.NmApSecMgmtSae != 0 && wpaFlags&nm.NmApSecMgmtPsk != 0:
		secType = "WPA2/WPA3"
	case rsnFlags&nm.NmApSecMgmtSae != 0:
		secType = "WPA3"
	case rsnFlags&nm.NmApSecMgmtPsk != 0:
		secType = "WPA2"
	case wpaFlags&nm.NmApSecMgmtPsk != 0:
		secType = "WPA"
	case wpaFlags&nm.NmApSecMgmt8021 != 0:
		secType = "WPA-ENT"
	case rsnFlags&nm.NmApSecMgmt8021 != 0:
		secType = "WPA2-ENT"
	case rsnFlags&nm.NmApSecMgmtSuiteB192 != 0:
		secType = "WPA3-ENT"
	case rsnFlags&nm.NmApSecMgmtOwe != 0:
		secType = "OWE"
	case rsnFlags&nm.NmApSecMgmtOweTm != 0:
		secType = "OWE-TM"
	case flags&nm.NmApFlagsPrivacy != 0:
		secType = "wep"
	case flags&nm.NmApFlagsPrivacy == 0 && wpaFlags == 0 && rsnFlags == 0:
		secType = secTypeOpen
	default:
		secType = secTypeUnknown
	}
	return secType
}

func FormatSSID(ssid []byte) string {
	if len(ssid) == 0 {
		return ssidHidden
	}
	return string(ssid)
}

func DetermineFrequency(hertz uint32) string {
	if hertz >= 2401 && hertz <= 2495 {
		return freq24GHz
	}
	if hertz >= 5150 && hertz <= 5895 {
		return freq5GHz
	}
	if hertz >= 5945 && hertz <= 7125 {
		return freq6GHz
	}
	return freqUnknown
}

// converts a frequency to a string and preserves its MHz
func FormatFrequencyLong(hertz uint32) string {
	return strconv.FormatUint(uint64(hertz), 10) + " MHz"
}

func DetermineChannel(freq uint32) uint32 {
	var channel uint32

	if freq >= 2412 && freq <= 2472 {
		channel = (freq - 2407) / 5
	} else if freq == 2484 {
		channel = 14
	} else if freq >= 5160 && freq <= 5855 {
		channel = (freq - 5000) / 5
	} else if freq == 5935 {
		channel = 2
	} else if freq >= 5955 && freq <= 7115 {
		channel = (freq - 5950) / 5
	}
	return channel
}

func FormatChannel(channel uint32) string {
	if channel == 0 {
		return "-"
	}
	return strconv.FormatUint(uint64(channel), 10)
}

func FormatStrength(strength uint8) string {
	if strength == 0 {
		return "-"
	}
	return strconv.FormatInt(int64(strength), 10) + "%"
}

// used for saved WiFi networks
func DetermineStatus(isNearby, isActive bool) string {
	switch {
	case isActive:
		return statusConnected

	case isNearby:
		return statusNearby

	default:
		return statusUnreachable
	}
}

// format MaxBitrate as a string, convert Kb/s to Gbit/s or Mbit/s
func FormatMaxBitrate(kbps uint32) string {
	switch {
	case kbps == 0:
		return "—"
	case kbps >= 1_000_000:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(kbps)/1_000_000), ".0") + " Gbit/s"
	default:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(kbps)/1000), ".0") + " Mbit/s"
	}
}

// converts the CLOCK_BOOTTIME seconds to a time.Time
func ClockBootTimeToTime(secs int32) time.Time {
	if secs < 0 {
		return time.Time{}
	}

	var ts unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &ts); err != nil {
		return time.Time{}
	}

	bootSecs, _ := ts.Unix()
	age := max(bootSecs-int64(secs), 0)
	return time.Now().Add(-time.Duration(age) * time.Second)
}

// format LastSeen to show absolute time
func FormatLastSeen(t time.Time) string {
	if t.IsZero() {
		return "Never"
	}
	return t.Format(time.TimeOnly)
}

// Joins items separated by a `;`, or returns "—" if there are none.
func FormatSlice(items []string) string {
	if len(items) == 0 {
		return "—"
	}
	return strings.Join(items, "; ")
}

func FormatAccessPointMode(mode uint32) string {
	switch mode {
	case nm.NmModeAdhoc:
		return "Ad-Hoc"
	case nm.NmModeInfra:
		return "infrastructure"
	case nm.NmModeAp:
		return "access point"
	case nm.NmModeMesh:
		return "mesh"
	}

	return "unknown"
}

func FormatBandwidth(hertz uint32) string {
	return strconv.FormatUint(uint64(hertz), 10) + " MHz"
}

func FormatSavedConnectionBand(band string) string {
	switch band {
	case "":
		return "Any"
	case "a":
		return "5 Ghz only"
	case "bg":
		return "2.4 Ghz only"
	case "6Ghz":
		return "6 Ghz only"
	}

	return band
}

func FormatSavedConnectionProto(p []string) string {
	if p == nil {
		return "allow WPA/RSN"
	}

	return FormatSlice(p)
}

// formats the NMSettingSecretFlags
func FormatSecretFlags(f nm.SecretFlags) string {
	if f == nm.SettingsConnectionSettingSecretFlagNone {
		return "System managed"
	}

	var flags []string
	if f.Has(nm.SettingsConnectionSettingSecretFlagAgentOwned) {
		flags = append(flags, "Managed by agent")
	}
	if f.Has(nm.SettingsConnectionSettingSecretFlagNotSaved) {
		flags = append(flags, "Ask every time")
	}
	if f.Has(nm.SettingsConnectionSettingSecretFlagNotRequired) {
		flags = append(flags, "Not required")
	}
	if unknown := f &^ nm.SettingsConnectionSettingSecretFlagsKnown; unknown != 0 {
		flags = append(flags, fmt.Sprintf("0x%x", uint32(unknown)))
	}

	return strings.Join(flags, ", ")
}

// propertiesToConnectionSettings parses a raw [nm.PropertiesMap]
// to a [nm.ConnectionSettings]
func propertiesToConnectionSettings(path godbus.ObjectPath, properties nm.PropertiesMap,
) (*nm.ConnectionSettings, error) {
	var uuid string
	autoConnect := true
	ssid := "unknown"
	var bssids []string
	var mode string
	var band string
	var hidden bool
	var macAddress string
	var keyMgmt string
	var authAlg string
	var proto []string
	var pskFlags uint32
	var wepKeyFlags uint32
	var wepKeyType uint32
	var wpsMethod uint32

	// filter out non-WiFi connections
	connBlock, ok := properties["connection"]
	if !ok || connBlock["type"].Value().(string) != nm.ConnectionSettingsWirelessBlock {
		return nil, nil
	}

	rawUuid, ok := connBlock["uuid"]
	if ok {
		uuid = rawUuid.Value().(string)
	}

	autoConn, ok := connBlock["autoconnect"]
	if ok {
		autoConnect = autoConn.Value().(bool)
	}

	wirelessBlock, ok := properties["802-11-wireless"]
	if !ok {
		return nil, fmt.Errorf("propertiesToConnectionSettings: 802-11-wireless block not found")
	}

	rawSsid, ok := wirelessBlock["ssid"]
	if ok {
		if ssidBytes, ok := rawSsid.Value().([]byte); ok {
			ssid = string(ssidBytes)
		}
	}

	seenBssids, ok := wirelessBlock["seen-bssids"]
	if ok {
		bssids = seenBssids.Value().([]string)
	}

	rawMode, ok := wirelessBlock["mode"]
	if ok {
		mode = rawMode.Value().(string)
	}

	rawBand, ok := wirelessBlock["band"]
	if ok {
		band = rawBand.Value().(string)
	}

	rawHidden, ok := wirelessBlock["hidden"]
	if ok {
		hidden = rawHidden.Value().(bool)
	}

	rawMac, ok := wirelessBlock["mac-address"]
	if ok {
		macAddress = rawMac.Value().(string)
	}

	securityBlock, ok := properties[nm.ConnectionSettingsWirelessSecurityBlock]
	if ok {
		rawKeyMgmt, ok := securityBlock["key-mgmt"]
		if ok {
			keyMgmt = rawKeyMgmt.Value().(string)
		}

		rawAuthAlg, ok := securityBlock["auth-alg"]
		if ok {
			authAlg = rawAuthAlg.Value().(string)
		}

		rawProto, ok := securityBlock["proto"]
		if ok {
			proto = rawProto.Value().([]string)
		}

		rawPsk, ok := securityBlock["psk-flags"]
		if ok {
			pskFlags = rawPsk.Value().(uint32)
		}

		rawWepKeyFlags, ok := securityBlock["wep-key-flags"]
		if ok {
			wepKeyFlags = rawWepKeyFlags.Value().(uint32)
		}

		rawWepKeyType, ok := securityBlock["wep-key-type"]
		if ok {
			wepKeyType = rawWepKeyType.Value().(uint32)
		}

		rawWpsMeth, ok := securityBlock["wps-method"]
		if ok {
			wpsMethod = rawWpsMeth.Value().(uint32)
		}
	}

	return &nm.ConnectionSettings{
		ConnectionPath: path,
		UUID:           uuid,
		AutoConnect:    autoConnect,
		SSID:           ssid,
		BSSIDs:         bssids,
		Mode:           mode,
		Band:           band,
		Hidden:         hidden,
		MacAddress:     macAddress,
		KeyMgmt:        keyMgmt,
		AuthAlg:        authAlg,
		Proto:          proto,
		PskFlags:       pskFlags,
		WepKeyFlags:    wepKeyFlags,
		WepKeyType:     nm.WepKeyType(wepKeyType),
		WpsMethod:      nm.WpsMethod(wpsMethod),
	}, nil
}
