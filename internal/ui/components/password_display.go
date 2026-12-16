package components

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"

	"github.com/thecentinol/tuwi/internal/config"
	"github.com/thecentinol/tuwi/internal/events"
)

type PasswordDisplayModal struct {
	theme *config.Theme
	keys  config.Keybindings

	connectionSSID, password string

	X, Y    int
	Width   int
	Focused bool
}

func NewPasswordDisplayModal(cfg config.AppConfig) PasswordDisplayModal {
	return PasswordDisplayModal{
		theme: &cfg.Theme,
		keys:  cfg.Keybinds,
	}
}

func (p PasswordDisplayModal) Init() tea.Cmd {
	return nil
}

func (p PasswordDisplayModal) Update(msg tea.Msg) (PasswordDisplayModal, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, p.keys.PasswordDisplayCopy.ToBubbles()):
			if err := p.copy(); err != nil {
				return p, events.ShowError(fmt.Errorf("failed to copy password: %w", err))
			}

		case key.Matches(msg, p.keys.Cancel.ToBubbles()):
			return p, events.DismissPasswordDisplayModal()
		}
	}

	return p, cmd
}

func (p PasswordDisplayModal) View() tea.View {
	container := NewBorderContent(
		p.theme.PasswordDisplay.Border.Color, p.theme.PasswordDisplay.BorderContent.Color, 0,
	)

	password := lipgloss.NewStyle().Foreground(p.theme.PasswordDisplay.Text).Render(p.password)

	return tea.NewView(container.Render(p.connectionSSID, password, p.Width))
}

func (p *PasswordDisplayModal) SetConnectionSSID(ssid string) {
	p.connectionSSID = ssid
}

func (p *PasswordDisplayModal) SetPassword(password string) {
	p.password = password
}

func (p *PasswordDisplayModal) copy() error {
	if len(p.password) == 0 {
		return nil
	}

	if err := clipboard.WriteAll(p.password); err != nil {
		return err
	}
	return nil
}
