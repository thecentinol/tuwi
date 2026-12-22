package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// temporary config for decoding into, see loadFile()
type config struct {
	// NOTE: unexported fields can't be populated by toml decoder
	Theme    customTheme `toml:"theme"`
	Keybinds keybinds    `toml:"keybinds"`
}

type customTheme struct {
	Preset string   `toml:"preset"`
	BG     HexColor `toml:"bg"`
	FG     HexColor `toml:"fg"`

	Border               HexColor `toml:"border"`
	BorderFocused        HexColor `toml:"border-focused"`
	BorderContent        HexColor `toml:"border-content"`
	BorderContentFocused HexColor `toml:"border-content-focused"`

	Success HexColor `toml:"success"`

	Table           TableTheme           `toml:"table"`
	Error           ErrorTheme           `toml:"error-modal"`
	PasswordInput   PasswordInputTheme   `toml:"password-input-modal"`
	PasswordDisplay PasswordDisplayTheme `toml:"password-display-modal"`
	Input           InputTheme           `toml:"input"`
	HelpMenu        HelpMenuTheme        `toml:"help-menu"`
	HelpView        HelpViewTheme        `toml:"help-view"`
}

type keybinds struct {
	ConnectSaved                  []string `toml:"connect-saved"`
	Disconnect                    []string `toml:"disconnect"`
	Forget                        []string `toml:"forget"`
	AutoConnect                   []string `toml:"auto-connect"`
	EditConnection                []string `toml:"edit-connection"`
	SaveUpdatedConnection         []string `toml:"save-updated-connection"`
	Scan                          []string `toml:"scan"`
	ConnectAvailable              []string `toml:"connect-available"`
	CopyInfoField                 []string `toml:"copy-info-field"`
	Up                            []string `toml:"up"`
	Down                          []string `toml:"down"`
	GoToTop                       []string `toml:"go-to-top"`
	GoToBottom                    []string `toml:"go-to-bottom"`
	CopyError                     []string `toml:"copy-error"`
	DismissError                  []string `toml:"dismiss-error"`
	OpenHelpMenu                  []string `toml:"open-help-menu"`
	TogglePasswordInputVisibility []string `toml:"toggle-password-visibility"`
	SubmitPassword                []string `toml:"submit-password"`
	ShowPassword                  []string `toml:"show-password"`
	CopyPassword                  []string `toml:"copy-password"`
	Cancel                        []string `toml:"cancel"`
	Quit                          []string `toml:"quit"`
}

// the config thats used throughout the app
type AppConfig struct {
	Theme    Theme
	Keybinds Keybindings
}

// applies non-nil colors to the *theme.Theme for the following fields exclusively:
// BG, FG, Border, BorderFocused, BorderContent, BorderContentFocused, Success
func (c *customTheme) applyTo(t *Theme) {
	if c.BG.Color != nil {
		t.BG = c.BG
	}
	if c.FG.Color != nil {
		t.FG = c.FG
	}
	if c.Border.Color != nil {
		t.Border = c.Border
	}
	if c.BorderFocused.Color != nil {
		t.BorderFocused = c.BorderFocused
	}
	if c.BorderContent.Color != nil {
		t.BorderContent = c.BorderContent
	}
	if c.BorderContentFocused.Color != nil {
		t.BorderContentFocused = c.BorderContentFocused
	}
	if c.Success.Color != nil {
		t.Success = c.Success
	}
}

func Load() (*AppConfig, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		slog.Warn("Could not determine user's config directory", "error", err)
		return defaultConfig(), err
	}

	path := filepath.Join(configDir, "tuwi", "config.toml")
	return loadFromPath(path)
}

func loadFromPath(path string) (*AppConfig, error) {
	cfg, err := loadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultConfig(), nil // no config file is fine
		}
		return defaultConfig(), err
	}

	return applyCfg(cfg), nil
}

func loadFile(path string) (*config, error) {
	file, err := os.Open(path)
	if err != nil {
		slog.Warn("Could not open config file", "path", path, "error", err)
		return nil, err
	}
	defer file.Close()

	var cfg config

	decoder := toml.NewDecoder(file)
	decoder.DisallowUnknownFields()
	decoder.EnableUnmarshalerInterface()

	var derr *toml.DecodeError

	errDec := decoder.Decode(&cfg)
	if errors.As(errDec, &derr) {
		row, col := derr.Position()
		slog.Error(
			"Failed to decode config file",
			"path", path, "row", row, "column", col, "error", errDec,
		)
		return nil, fmt.Errorf("error %s occurred at row %v column %v", derr.String(), row, col)
	}
	validThemes := map[string]struct{}{
		defaultPreset:      {},
		customPreset:       {},
		rosePinePreset:     {},
		rosePineMoonPreset: {},
	}
	if _, valid := validThemes[cfg.Theme.Preset]; !valid && cfg.Theme.Preset != "" {
		slog.Error("User provided invalid theme configuration", "preset", cfg.Theme.Preset)
		return nil, fmt.Errorf("invalid theme preset")
	}

	return &cfg, nil
}

func defaultConfig() *AppConfig {
	return &AppConfig{
		Theme:    DefaultTheme,
		Keybinds: DefaultKeybinds,
	}
}

func applyCfg(cfg *config) *AppConfig {
	appCfg := defaultConfig()

	t := applyTheme(&cfg.Theme)
	appCfg.Theme = *t

	applyKeys := func(dst *Binding, keys []string) {
		if len(keys) > 0 && keys[0] != "" {
			dst.Keys = keys
			dst.HelpKey = keys[0]
		}
	}

	applyKeys(&appCfg.Keybinds.WifiConnectSaved, cfg.Keybinds.ConnectSaved)
	applyKeys(&appCfg.Keybinds.WifiDisconnect, cfg.Keybinds.Disconnect)
	applyKeys(&appCfg.Keybinds.WifiForget, cfg.Keybinds.Forget)
	applyKeys(&appCfg.Keybinds.WifiAutoConnect, cfg.Keybinds.AutoConnect)
	applyKeys(&appCfg.Keybinds.WifiEdit, cfg.Keybinds.EditConnection)
	applyKeys(&appCfg.Keybinds.WifiEditSave, cfg.Keybinds.SaveUpdatedConnection)
	applyKeys(&appCfg.Keybinds.WifiScan, cfg.Keybinds.Scan)
	applyKeys(&appCfg.Keybinds.WifiConnectAvailable, cfg.Keybinds.ConnectAvailable)
	applyKeys(&appCfg.Keybinds.CopyInfoField, cfg.Keybinds.CopyInfoField)
	applyKeys(&appCfg.Keybinds.Up, cfg.Keybinds.Up)
	applyKeys(&appCfg.Keybinds.Down, cfg.Keybinds.Down)
	applyKeys(&appCfg.Keybinds.GotoTop, cfg.Keybinds.GoToTop)
	applyKeys(&appCfg.Keybinds.GotoBottom, cfg.Keybinds.GoToBottom)
	applyKeys(&appCfg.Keybinds.ErrorCopy, cfg.Keybinds.CopyError)
	applyKeys(&appCfg.Keybinds.ErrorDismiss, cfg.Keybinds.DismissError)
	applyKeys(&appCfg.Keybinds.OpenHelpMenu, cfg.Keybinds.OpenHelpMenu)
	applyKeys(&appCfg.Keybinds.PasswordInputVisibility, cfg.Keybinds.TogglePasswordInputVisibility)
	applyKeys(&appCfg.Keybinds.PasswordInputSubmit, cfg.Keybinds.SubmitPassword)
	applyKeys(&appCfg.Keybinds.PasswordDisplayVisibility, cfg.Keybinds.ShowPassword)
	applyKeys(&appCfg.Keybinds.PasswordDisplayCopy, cfg.Keybinds.CopyPassword)
	applyKeys(&appCfg.Keybinds.Cancel, cfg.Keybinds.Cancel)
	applyKeys(&appCfg.Keybinds.Quit, cfg.Keybinds.Quit)

	return appCfg
}

func applyTheme(ct *customTheme) *Theme {
	var t Theme
	switch ct.Preset {
	case rosePinePreset:
		t = RosePine
	case rosePineMoonPreset:
		t = RosePineMoon
	case customPreset:
		// allows full custom theming
	default:
		t = DefaultTheme
	}

	ct.applyTo(&t)
	ct.Table.ApplyTo(&t)
	ct.Error.ApplyTo(&t)
	ct.PasswordInput.ApplyTo(&t)
	ct.PasswordDisplay.ApplyTo(&t)
	ct.Input.ApplyTo(&t)
	ct.HelpMenu.ApplyTo(&t)
	ct.HelpView.ApplyTo(&t)

	return &t
}
