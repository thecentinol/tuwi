package components

import (
	"fmt"
	"log/slog"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"

	"github.com/thecentinol/tuwi/internal/config"
	"github.com/thecentinol/tuwi/internal/events"
)

type ErrorModel struct {
	theme *config.Theme
	Text  string

	Width     int
	Height    int
	MaxHeight int
	X         int
	Y         int

	keys      config.Keybindings
	IsFocused bool
}

func NewErrorModal(cfg config.AppConfig) ErrorModel {
	return ErrorModel{
		theme: &cfg.Theme,
		keys:  cfg.Keybinds,
	}
}

func (e ErrorModel) Init() tea.Cmd {
	return nil
}

func (e ErrorModel) Update(msg tea.Msg) (ErrorModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, e.keys.ErrorDismiss.ToBubbles()):
			return e, events.DismissError()

		case key.Matches(msg, e.keys.ErrorCopy.ToBubbles()):
			err := e.copy()
			if err != nil {
				slog.Error("Failed to copy error modal text", "error", err)
				e.SetText(fmt.Sprintf("failed to copy to clipboard: %s", err.Error()))
			}
		}
	}

	return e, cmd
}

func (e ErrorModel) View() tea.View {
	// wrap the text.
	wrapped := lipgloss.NewStyle().
		Foreground(e.theme.Error.Text.Color).
		Width(e.Width - 2).
		Render(e.Text)

	container := NewBorderContent(
		e.theme.Error.Border.Color, e.theme.Error.BorderContent.Color, e.Height-2,
	)
	return tea.NewView(container.Render("Error:", wrapped, e.Width))
}

// This is used in root Model's Update().
func (e *ErrorModel) SetText(text string) {
	e.Text = text
	wrapped := lipgloss.NewStyle().
		Width(e.Width - 2).
		Render(e.Text)

	lines := strings.Count(wrapped, "\n") + 1
	e.Height = min(lines+2, e.MaxHeight)
}

func (e ErrorModel) HelpView() []key.Binding {
	help := []key.Binding{
		e.keys.ErrorCopy.ToBubbles(),
		e.keys.ErrorDismiss.ToBubbles(),
	}
	return help
}

func (e *ErrorModel) copy() error {
	if e.Text == "" {
		return nil
	}
	if err := clipboard.WriteAll(e.Text); err != nil {
		return err
	}
	return nil
}
