package components

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/thecentinol/tuwi/internal/config"
	"github.com/thecentinol/tuwi/internal/events"
)

type PasswordInputModel struct {
	theme *config.Theme
	Input textinput.Model
	keys  config.Keybindings

	Content string

	X       int // x-coordinate for layering in root model
	Y       int // y-coordinate for layering in root model
	Width   int
	Focused bool
}

func NewPasswordInputModal(cfg config.AppConfig) PasswordInputModel {
	i := textinput.New()
	i.Placeholder = "Enter Password"
	i.SetVirtualCursor(true)
	i.Focus()
	i.EchoMode = textinput.EchoPassword

	s := i.Styles()
	s.Focused.Text = lipgloss.NewStyle().
		Foreground(cfg.Theme.Input.TextFocused.Color)

	s.Focused.Placeholder = lipgloss.NewStyle().
		Foreground(cfg.Theme.Input.PlaceholderFocused.Color)

	s.Blurred.Text = lipgloss.NewStyle().
		Foreground(cfg.Theme.Input.TextBlurred.Color)

	s.Blurred.Placeholder = lipgloss.NewStyle().
		Foreground(cfg.Theme.Input.PlaceholderBlurred.Color)

	s.Cursor.Color = cfg.Theme.Input.Cursor
	s.Cursor.Blink = true
	i.SetStyles(s)

	return PasswordInputModel{
		theme: &cfg.Theme,
		Input: i,
		keys:  cfg.Keybinds,
	}
}

func (p PasswordInputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (p PasswordInputModel) Update(msg tea.Msg) (PasswordInputModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, p.keys.PasswordInputVisibility.ToBubbles()):
			if p.Input.EchoMode == textinput.EchoPassword {
				p.Input.EchoMode = textinput.EchoNormal
			} else {
				p.Input.EchoMode = textinput.EchoPassword
			}
		case key.Matches(msg, p.keys.PasswordInputSubmit.ToBubbles()):
			password := p.Input.Value()
			p.Input.Reset()
			return p, handlePasswordInputSubmit(password)
		case key.Matches(msg, p.keys.Cancel.ToBubbles()):
			p.Input.Reset()
			return p, handlePasswordClose()
		}
	}

	p.Input, cmd = p.Input.Update(msg)
	return p, cmd
}

func (p PasswordInputModel) View() tea.View {
	container := NewBorderContent(
		p.theme.PasswordInput.Border.Color, p.theme.PasswordInput.BorderContent.Color, 0,
	)

	input := lipgloss.JoinHorizontal(
		lipgloss.Left,
		p.Input.View(),
		passwordIcon(p.Input.EchoMode == textinput.EchoPassword),
	)

	return tea.NewView(container.Render(p.Content, input, p.Width))
}

func (p PasswordInputModel) HelpView() []key.Binding {
	help := []key.Binding{
		p.keys.PasswordInputVisibility.ToBubbles(),
		p.keys.PasswordInputSubmit.ToBubbles(),
		p.keys.Cancel.ToBubbles(),
	}
	return help
}

func handlePasswordInputSubmit(password string) tea.Cmd {
	return func() tea.Msg {
		return events.PasswordInputResultMsg{
			Cancelled: false,
			Password:  password,
		}
	}
}

func handlePasswordClose() tea.Cmd {
	return func() tea.Msg {
		return events.PasswordInputResultMsg{
			Cancelled: true,
			Password:  "",
		}
	}
}

func passwordIcon(hidden bool) string {
	icon := lipgloss.NewStyle().
		Foreground(lipgloss.Green).
		Render("◉")

	if hidden {
		return "○"
	}
	return icon
}
