package ui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/thecentinol/tuwi/internal/config"
	"github.com/thecentinol/tuwi/internal/dbus"
	"github.com/thecentinol/tuwi/internal/events"
	nm "github.com/thecentinol/tuwi/internal/networkmanager"
	comp "github.com/thecentinol/tuwi/internal/ui/components"
	apphelp "github.com/thecentinol/tuwi/internal/ui/help"
	"github.com/thecentinol/tuwi/internal/ui/info"
	"github.com/thecentinol/tuwi/internal/ui/wifi"
)

type Focused string

const (
	FocusWifiSaved            Focused = "wifi-saved"
	FocusWifiAvailable        Focused = "wifi-available"
	FocusInfoPane             Focused = "info-pane"
	FocusHelpMenu             Focused = "help-menu"
	FocusPasswordInputModal   Focused = "password-input-modal"
	FocusPasswordDisplayModal Focused = "password-display-modal"
	FocusErrorModal           Focused = "error-modal"
)

type Model struct {
	Client *dbus.Client
	width  int
	height int
	focus  Focused
	help   help.Model
	keys   config.Keybindings
	theme  *config.Theme

	wifiSaved       wifi.SavedModel
	wifiAvailable   wifi.AvailableModel
	selectedNetwork *nm.AccessPointProperties

	infoPane info.Model

	HelpMenu     apphelp.Model
	showHelpMenu bool

	passwordInputModal     comp.PasswordInputModel
	showPasswordInputModal bool

	passwordDisplayModal     comp.PasswordDisplayModal
	showPasswordDisplayModal bool

	errorModal     comp.ErrorModel
	showErrorModal bool

	startupErr error
}

func NewModel(client *dbus.Client, cfg config.AppConfig) Model {
	state := &wifi.State{}

	return Model{
		Client:               client,
		focus:                FocusWifiSaved,
		help:                 help.New(),
		wifiSaved:            wifi.NewWifiSavedModel(client, state, cfg),
		wifiAvailable:        wifi.NewWifiAvailableModel(client, state, cfg),
		infoPane:             info.NewInfoModel(client, cfg),
		HelpMenu:             apphelp.NewHelpMenu(cfg),
		passwordInputModal:   comp.NewPasswordInputModal(cfg),
		passwordDisplayModal: comp.NewPasswordDisplayModal(cfg),
		errorModal:           comp.NewErrorModal(cfg),
		keys:                 cfg.Keybinds,
		theme:                &cfg.Theme,
	}
}

func (m Model) SetStartupError(err error) Model {
	m.startupErr = err
	return m
}

func (m Model) showStartupError() tea.Cmd {
	if m.startupErr != nil {
		return events.ShowError(m.startupErr)
	}
	return nil
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.showStartupError(),
		m.wifiSaved.Init(),
		m.wifiAvailable.Init(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		cmd = m.handleKeyPressMsg(msg)
		cmds = append(cmds, cmd)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.setDimensions()

	case events.WifiListChangedMsg:
		m.syncInfoPane()

	case events.TableCursorMovedMsg:
		m.syncInfoPane()

	case events.OpenHelpMenuMsg:
		m.showHelpMenu = true
		return m, m.HelpMenu.Init()

	case events.CloseHelpMenuMsg:
		m.showHelpMenu = false
		// TODO: get previous focus before the HelpMenu was opened and switch back to that.
		m.focus = FocusWifiAvailable

	case events.ShowPasswordInputModalMsg:
		m.showPasswordInputModal = true
		m.focus = FocusPasswordInputModal
		m.selectedNetwork = msg.Network
		m.passwordInputModal.Content = string(msg.Network.SSID)
		return m, m.passwordInputModal.Init()

	case events.ShowPasswordDisplayModalMsg:
		m.showPasswordDisplayModal = true
		m.focus = FocusPasswordDisplayModal
		m.passwordDisplayModal.SetConnectionSSID(msg.ConnectionSSID)
		m.passwordDisplayModal.SetPassword(msg.Password)
		return m, m.passwordDisplayModal.Init()

	case events.PasswordInputResultMsg:
		m.showPasswordInputModal = false

		if msg.Cancelled {
			return m, nil
		}

		return m, func() tea.Msg {
			return events.WifiConnectReqMsg{
				Network:  m.selectedNetwork,
				Password: msg.Password,
			}
		}
	case events.ShowErrorMsg:
		m.showErrorModal = true
		m.focus = FocusErrorModal
		m.errorModal.SetText(msg.Err.Error())
		return m, m.errorModal.Init()

	case events.DismissPasswordDisplayModalMsg:
		m.showPasswordDisplayModal = false

	case events.DismissErrorMsg:
		m.showErrorModal = false

	default:
		m.wifiSaved, cmd = m.wifiSaved.Update(msg)
		cmds = append(cmds, cmd)

		m.wifiAvailable, cmd = m.wifiAvailable.Update(msg)
		cmds = append(cmds, cmd)

		m.infoPane, cmd = m.infoPane.Update(msg)
		cmds = append(cmds, cmd)

		if m.showPasswordInputModal {
			m.passwordInputModal, cmd = m.passwordInputModal.Update(msg)
			cmds = append(cmds, cmd)
		}
		if m.showPasswordDisplayModal {
			m.passwordDisplayModal, cmd = m.passwordDisplayModal.Update(msg)
			cmds = append(cmds, cmd)
		}
		if m.showErrorModal {
			m.errorModal, cmd = m.errorModal.Update(msg)
			cmds = append(cmds, cmd)
		}
		if m.showHelpMenu {
			m.HelpMenu, cmd = m.HelpMenu.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	m.wifiSaved.IsFocused = m.focus == FocusWifiSaved
	m.wifiAvailable.IsFocused = m.focus == FocusWifiAvailable
	m.passwordInputModal.Focused = m.focus == FocusPasswordInputModal
	m.passwordDisplayModal.Focused = m.focus == FocusPasswordDisplayModal
	m.infoPane.Focused = m.focus == FocusInfoPane
	m.HelpMenu.IsFocused = m.focus == FocusHelpMenu

	return m, tea.Batch(cmds...)
}

func (m Model) View() tea.View {
	var view tea.View
	wifiSavedView := m.wifiSaved.View().Content
	wifiAvailableView := m.wifiAvailable.View().Content
	kbView := m.HelpMenu.View().Content
	helpView := m.HelpView()
	passwordInputView := m.passwordInputModal.View().Content
	passwordDisplayView := m.passwordDisplayModal.View().Content
	errorModalView := m.errorModal.View().Content
	infoView := m.infoPane.View().Content

	wifiView := lipgloss.JoinVertical(
		lipgloss.Left,
		wifiSavedView,
		wifiAvailableView,
	)

	main := lipgloss.JoinHorizontal(
		lipgloss.Top,
		wifiView,
		infoView,
	)

	base := lipgloss.NewLayer(
		lipgloss.JoinVertical(
			lipgloss.Left,
			main,
			helpView,
		),
	).Z(0)

	layers := []*lipgloss.Layer{base}

	if m.showPasswordInputModal && !m.showErrorModal {
		modal := lipgloss.NewLayer(passwordInputView).
			Z(1).
			X(m.passwordInputModal.X).
			Y(m.passwordInputModal.Y)

		layers = append(layers, modal)
	}

	if m.showPasswordDisplayModal && !m.showErrorModal {
		modal := lipgloss.NewLayer(passwordDisplayView).
			Z(1).
			X(m.passwordDisplayModal.X).
			Y(m.passwordDisplayModal.Y)

		layers = append(layers, modal)
	}

	if m.showErrorModal && !m.showPasswordInputModal {
		errorModal := lipgloss.NewLayer(errorModalView).
			Z(1).
			X(m.errorModal.X).
			Y(m.errorModal.Y)

		layers = append(layers, errorModal)
	}

	if m.showHelpMenu && !m.showErrorModal && !m.showPasswordInputModal {
		kbModal := lipgloss.NewLayer(kbView).
			Z(1).
			X(m.HelpMenu.GetXposition()).
			Y(m.HelpMenu.GetYposition())

		layers = append(layers, kbModal)
	}

	comp := lipgloss.NewCompositor(layers...)
	view.SetContent(comp.Render())
	view.BackgroundColor = m.theme.BG
	view.AltScreen = true
	return view
}

func (m *Model) handleKeyPressMsg(msg tea.KeyPressMsg) tea.Cmd {
	var cmd tea.Cmd
	switch {
	case m.showPasswordInputModal:
		m.passwordInputModal, cmd = m.passwordInputModal.Update(msg)

	case m.showPasswordDisplayModal && !m.showErrorModal:
		m.passwordDisplayModal, cmd = m.passwordDisplayModal.Update(msg)

	case key.Matches(msg, m.keys.Quit.ToBubbles()):
		return tea.Quit

	case m.showErrorModal:
		m.focus = FocusErrorModal
		m.errorModal, cmd = m.errorModal.Update(msg)

	case key.Matches(msg, m.keys.OpenHelpMenu.ToBubbles()):
		m.focus = FocusHelpMenu
		return events.OpenHelpMenu()

	case m.showHelpMenu:
		m.HelpMenu, cmd = m.HelpMenu.Update(msg)

	case key.Matches(msg, m.keys.FocusedWifiSaved.ToBubbles()):
		m.focus = FocusWifiSaved
		m.syncInfoPane()

	case key.Matches(msg, m.keys.FocusedWifiAvailable.ToBubbles()):
		m.focus = FocusWifiAvailable
		m.syncInfoPane()

	case key.Matches(msg, m.keys.FocusedInfoPane.ToBubbles()):
		m.focus = FocusInfoPane

	case m.wifiSaved.IsFocused:
		m.wifiSaved, cmd = m.wifiSaved.Update(msg)

	case m.wifiAvailable.IsFocused:
		m.wifiAvailable, cmd = m.wifiAvailable.Update(msg)

	case m.infoPane.Focused:
		m.infoPane, cmd = m.infoPane.Update(msg)
	}

	return cmd
}

func (m Model) HelpView() string {
	var help []key.Binding

	if m.showPasswordInputModal {
		help = append(help, m.passwordInputModal.HelpView()...)
	}
	if m.showHelpMenu {
		help = append(help, m.HelpMenu.HelpView()...)
	}
	if m.focus == FocusErrorModal {
		help = append(help, m.errorModal.HelpView()...)
	}
	if m.focus == FocusWifiSaved {
		help = append(help, m.wifiSaved.HelpView()...)
	}
	if m.focus == FocusWifiAvailable && !m.showPasswordInputModal {
		help = append(help, m.wifiAvailable.HelpView()...)
	}
	if m.focus == FocusInfoPane && !m.showPasswordInputModal {
		help = append(help, m.infoPane.HelpView()...)
	}

	help = append(help, m.keys.Quit.ToBubbles())

	if !m.showHelpMenu && !m.showErrorModal && !m.showPasswordInputModal {
		help = append(help, m.keys.OpenHelpMenu.ToBubbles())
	}

	render := m.help
	render.Styles.Ellipsis = lipgloss.NewStyle().
		Foreground(m.theme.HelpView.Ellipsis)

	render.Styles.ShortKey = lipgloss.NewStyle().
		Foreground(m.theme.HelpView.ShortKey)

	render.Styles.ShortDesc = lipgloss.NewStyle().
		Foreground(m.theme.HelpView.ShortDesc)

	render.Styles.ShortSeparator = lipgloss.NewStyle().
		Foreground(m.theme.HelpView.ShortSeparator)

	render.Styles.FullKey = lipgloss.NewStyle().
		Foreground(m.theme.HelpView.FullKey)

	render.Styles.FullDesc = lipgloss.NewStyle().
		Foreground(m.theme.HelpView.FullDesc)

	render.Styles.FullSeparator = lipgloss.NewStyle().
		Foreground(m.theme.HelpView.FullSeparator)

	return render.ShortHelpView(help)
}

func (m *Model) syncInfoPane() {
	switch m.focus {
	case FocusWifiSaved:
		m.infoPane.SetContent(m.wifiSaved.InfoFields())
	case FocusWifiAvailable:
		m.infoPane.SetContent(m.wifiAvailable.InfoFields())
	}
}
