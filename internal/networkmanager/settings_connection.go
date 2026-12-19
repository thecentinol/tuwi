package networkmanager

import (
	"fmt"

	godbus "github.com/godbus/dbus/v5"

	"github.com/thecentinol/tuwi/internal/dbus"
)

const (
	settingsConnectionIface = settingsIface + ".Connection"

	// Methods
	settingsConnectionUpdate      = settingsConnectionIface + ".Update"
	settingsConnectionDelete      = settingsConnectionIface + ".Delete"
	settingsConnectionGetSettings = settingsConnectionIface + ".GetSettings"
	settingsConnectionGetSecrets  = settingsConnectionIface + ".GetSecrets"

	// NMSettingSecretFlags
	SettingsConnectionSettingSecretFlagNone        SecretFlags = 0
	SettingsConnectionSettingSecretFlagAgentOwned  SecretFlags = 1 << 0
	SettingsConnectionSettingSecretFlagNotSaved    SecretFlags = 1 << 1
	SettingsConnectionSettingSecretFlagNotRequired SecretFlags = 1 << 2
	SettingsConnectionSettingSecretFlagsKnown                  = SettingsConnectionSettingSecretFlagAgentOwned |
		SettingsConnectionSettingSecretFlagNotSaved | SettingsConnectionSettingSecretFlagNotRequired

	// the top level block's of settings map returned from ...Settings.Connection.GetSettings().
	// the map type := map[string]map[string]godbus.Variant
	ConnectionSettingsConnectionBlock       = "connection"               // the connection block
	ConnectionSettingsWirelessBlock         = "802-11-wireless"          // the 802-11-wirless block
	ConnectionSettingsWirelessSecurityBlock = "802-11-wireless-security" // the 802-11-wirless-security block
	ConnectionSettingsIpv4Block             = "ipv4"                     // the IPv4 block
	ConnectionSettingsIpv6Block             = "ipv6"                     // the IPv6 block

	// for 'setting_name' arg passed to [ConnectionSettings.GetSecrets]
	SettingsNameWirelessSecurity = ConnectionSettingsWirelessSecurityBlock
)

var SettingsConnection settingsConnection

type settingsConnection struct{}

// return type from ...Settings.Connection.GetSettings().
// Does not include all settings, just the ones that are needed/wanted.
type ConnectionSettings struct {
	ConnectionPath godbus.ObjectPath

	// connection block
	UUID        string
	AutoConnect bool // default is true

	// 802-11-wireless block
	SSID       string
	BSSIDs     []string
	Mode       string
	Band       string
	Hidden     bool
	MacAddress string

	// 802-11-wireless-security block
	KeyMgmt     string
	AuthAlg     string
	Proto       []string
	PskFlags    uint32
	WepKeyFlags uint32
	WepKeyType  WepKeyType
	WpsMethod   WpsMethod
}

func (settingsConnection) Update(c *dbus.Client, path godbus.ObjectPath,
	settings PropertiesMap,
) error {
	obj := c.Conn.Object(baseIface, path)
	call := obj.Call(settingsConnectionUpdate, 0, settings)
	if call.Err != nil {
		return fmt.Errorf("Update: %w", call.Err)
	}
	return nil
}

func (settingsConnection) Delete(c *dbus.Client, conPath godbus.ObjectPath) error {
	obj := c.Conn.Object(baseIface, conPath)
	call := obj.Call(settingsConnectionDelete, 0)

	if call.Err != nil {
		return fmt.Errorf("DeleteConnection: %w", call.Err)
	}

	return nil
}

func (settingsConnection) GetSettings(c *dbus.Client, path godbus.ObjectPath,
) (PropertiesMap, error) {
	var properties PropertiesMap

	obj := c.Conn.Object(baseIface, path)
	err := obj.Call(settingsConnectionGetSettings, 0).Store(&properties)
	if err != nil {
		return nil, fmt.Errorf("GetSettings: store: %w", err)
	}

	// Strip deprecated IPv6 address/route fields,
	// callers should use address-data and route-data
	if ipv6, ok := properties["ipv6"]; ok {
		delete(ipv6, "addresses")
		delete(ipv6, "routes")
	}

	return properties, nil
}

func (settingsConnection) GetSecrets(c *dbus.Client, path godbus.ObjectPath, settingName string,
) (
	map[string]map[string]godbus.Variant, error,
) {
	obj := c.Conn.Object(baseIface, path)
	call := obj.Call(settingsConnectionGetSecrets, 0, settingName)

	if call.Err != nil {
		return nil, fmt.Errorf("GetSecrets: failed to get secrets: %w", call.Err)
	}

	var secrets map[string]map[string]godbus.Variant
	if err := call.Store(&secrets); err != nil {
		return nil, fmt.Errorf("GetSecrets: failed to get secrets: %w", err)
	}

	return secrets, nil
}
