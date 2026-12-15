package events

import (
	tea "charm.land/bubbletea/v2"

	nm "github.com/thecentinol/tuwi/internal/networkmanager"
)

type (
	ShowPasswordInputModalMsg struct {
		Network *nm.AccessPointProperties
	}
	PasswordInputResultMsg struct {
		Cancelled bool
		Password  string
	}
	ShowPasswordDisplayModalMsg struct {
		ConnectionSSID, Password string
	}
	DismissPasswordDisplayModalMsg struct{}
)

type (
	OpenHelpMenuMsg  struct{}
	CloseHelpMenuMsg struct{}
)

type TableCursorMovedMsg struct {
	Idx int
}

// returns OpenHelpMenuMsg{}
func OpenHelpMenu() tea.Cmd {
	return func() tea.Msg {
		return OpenHelpMenuMsg{}
	}
}

// returns CloseHelpMenuMsg{}
func CloseHelpMenu() tea.Cmd {
	return func() tea.Msg {
		return CloseHelpMenuMsg{}
	}
}

func ShowPasswordDisplayModal(connectionSSID, password string) tea.Cmd {
	return func() tea.Msg {
		return ShowPasswordDisplayModalMsg{Password: password, ConnectionSSID: connectionSSID}
	}
}

func DismissPasswordDisplayModal() tea.Cmd {
	return func() tea.Msg {
		return DismissPasswordDisplayModalMsg{}
	}
}
