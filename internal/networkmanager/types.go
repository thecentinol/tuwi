package networkmanager

import (
	"fmt"

	godbus "github.com/godbus/dbus/v5"
)

const (
	// NMWepKeyType
	wepKeyTypeUnknown    WepKeyType = 0
	wepKeyTypeKey        WepKeyType = 1
	wepKeyTypePassphrase WepKeyType = 2

	// wps-method flags
	wpsMethodDefault    WpsMethod = 0
	wpsMethodDisabled   WpsMethod = 1 << 0
	wpsMethodAuto       WpsMethod = 1 << 1
	wpsMethodPbc        WpsMethod = 1 << 2
	wpsMethodPin        WpsMethod = 1 << 3
	wpsMethodPinDisplay WpsMethod = 1 << 4
)

// NearbyConnection is a saved connection that is currently in range
type NearbyConnection struct {
	Connection ConnectionSettings
	AP         *AccessPointProperties
}

type (
	// the map type used for properties (settings, secrets, etc)
	PropertiesMap map[string]map[string]godbus.Variant
	// used for NMSettingSecretFlags bitmask
	SecretFlags uint32
	// used for NMWepKeyType
	WepKeyType uint32
	// used as the WpsMethod type in SavedConnection
	WpsMethod uint32
)

// Has checks if a SecretFlags has the given flag
func (f SecretFlags) Has(flag SecretFlags) bool { return f&flag != 0 }

// String returns the string representation of a NMWepKeyType
func (t WepKeyType) String() string {
	switch t {
	case wepKeyTypeUnknown:
		return "Unknown"
	case wepKeyTypeKey:
		return "Key"
	case wepKeyTypePassphrase:
		return "Passphrase"
	}

	return fmt.Sprintf("Unknown (%d)", uint32(t))
}

// String returns the string representation of a WpsMethod
func (m WpsMethod) String() string {
	switch m {
	case wpsMethodDefault:
		return "Default"
	case wpsMethodDisabled:
		return "Disabled"
	case wpsMethodAuto:
		return "Auto"
	case wpsMethodPbc:
		return "Push Button Connect"
	case wpsMethodPin:
		return "PIN"
	case wpsMethodPinDisplay:
		return "PIN (display)"
	}

	return fmt.Sprintf("0x%x", uint32(m))
}
