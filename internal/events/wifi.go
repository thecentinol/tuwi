package events

import (
	tea "charm.land/bubbletea/v2"

	nm "github.com/thecentinol/tuwi/internal/networkmanager"
)

type (
	// initial saved connections have loaded
	SavedWifiMsg struct{ Networks []nm.ConnectionSettings }
	// initial available access points have loaded
	AvailableWifiMsg struct{ Networks []nm.AccessPointProperties }

	// used when the saved or available wifi list has changed
	// so the info pane must be updated
	WifiListChangedMsg struct{}

	OpenEditModalMsg  struct{ Connection *nm.ConnectionSettings }
	CloseEditModalMsg struct{}
)

type WifiConnectReqMsg struct {
	Network  *nm.AccessPointProperties
	Password string
}

func WifiListChanged() tea.Cmd {
	return func() tea.Msg {
		return WifiListChangedMsg{}
	}
}

func OpenEditModal(connection *nm.ConnectionSettings) tea.Cmd {
	return func() tea.Msg {
		return OpenEditModalMsg{Connection: connection}
	}
}

func CloseEditModal() tea.Cmd {
	return func() tea.Msg {
		return CloseEditModalMsg{}
	}
}
