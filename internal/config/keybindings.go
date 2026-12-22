package config

import (
	"charm.land/bubbles/v2/key"
)

const (
	global = "global"

	// ViewName
	globalView          = global
	wifiSavedView       = "wifi-saved"
	wifiAvailableView   = "wifi-available"
	infoView            = "info"
	errModalView        = "error-modal"
	passwordInputView   = "password-input-modal"
	passwordDisplayView = "password-display-modal"

	// Group
	globalGroup          = global
	wifiSavedGroup       = "saved connections"
	wifiAvailableGroup   = "available networks"
	infoGroup            = "info menu"
	navGroup             = "navigation"
	errModalGroup        = "error modal"
	passwordInputGroup   = "password input modal"
	passwordDisplayGroup = "password display modal"

	// Keys
	keyEnter = "enter"
	keyEsc   = "esc"
)

type Keybindings struct {
	// NOTE: if you change a bindings ViewName, be sure to update the Focused consts
	// in the root model

	// Global
	FocusedWifiSaved     Binding
	FocusedWifiAvailable Binding
	FocusedInfoPane      Binding
	Cancel               Binding // closes help menu & password display modal
	OpenHelpMenu         Binding
	Quit                 Binding

	// WiFi
	WifiConnectSaved     Binding
	WifiDisconnect       Binding
	WifiForget           Binding
	WifiAutoConnect      Binding
	WifiScan             Binding
	WifiConnectAvailable Binding
	WifiEdit             Binding
	WifiEditSave         Binding

	// Info
	CopyInfoField Binding

	// Navigation
	Up         Binding
	Down       Binding
	GotoTop    Binding
	GotoBottom Binding

	// Error modal
	ErrorDismiss Binding
	ErrorCopy    Binding

	// Password input modal
	PasswordInputVisibility Binding
	PasswordInputSubmit     Binding

	// Password display modal
	PasswordDisplayVisibility Binding
	PasswordDisplayCopy       Binding
}

type Binding struct {
	// used to match against which View is focused so we can display keybindings for the
	// focused View at the top of the help menu.
	ViewName string
	Group    string // used for grouping in the help menu

	Keys []string

	HelpKey         string // which key to display in the help view
	HelpDescription string // the help text for bubbles key.Binding.Help
	Description     string // the longer full description displayed in the help menu
}

type BindingGroup struct {
	Title    string
	Bindings []Binding
}

var DefaultKeybinds = Keybindings{
	// Global
	FocusedWifiSaved: Binding{
		ViewName:        globalView,
		Group:           globalGroup,
		Keys:            []string{"1"},
		HelpKey:         "1",
		HelpDescription: "",
		Description:     "Switch focus to saved wifi connections pane",
	},
	FocusedWifiAvailable: Binding{
		ViewName:        globalView,
		Group:           globalGroup,
		Keys:            []string{"2"},
		HelpKey:         "2",
		HelpDescription: "",
		Description:     "Switch focus to available wifi networks pane",
	},
	FocusedInfoPane: Binding{
		ViewName:        globalView,
		Group:           globalGroup,
		Keys:            []string{"3"},
		HelpKey:         "3",
		HelpDescription: "",
		Description:     "Switch focus to info pane",
	},
	Cancel: Binding{
		ViewName:        globalView,
		Group:           globalGroup,
		Keys:            []string{keyEsc},
		HelpKey:         keyEsc,
		HelpDescription: "cancel",
		Description:     "Cancel",
	},
	OpenHelpMenu: Binding{
		ViewName:        globalView,
		Group:           globalGroup,
		Keys:            []string{"?"},
		HelpKey:         "?",
		HelpDescription: "Help",
		Description:     "Open help menu",
	},
	Quit: Binding{
		ViewName:        globalView,
		Group:           globalGroup,
		Keys:            []string{"q", "ctrl+c"},
		HelpKey:         "q",
		HelpDescription: "quit",
		Description:     "Quit the application",
	},

	// WiFi saved
	WifiConnectSaved: Binding{
		ViewName:        wifiSavedView,
		Group:           wifiSavedGroup,
		Keys:            []string{keyEnter},
		HelpKey:         keyEnter,
		HelpDescription: "connect",
		Description:     "Connect",
	},
	WifiDisconnect: Binding{
		ViewName:        wifiSavedView,
		Group:           wifiSavedGroup,
		Keys:            []string{"d"},
		HelpKey:         "d",
		HelpDescription: "disconnect",
		Description:     "Disconnect from current WiFi network",
	},
	WifiForget: Binding{
		ViewName:        wifiSavedView,
		Group:           wifiSavedGroup,
		Keys:            []string{"f"},
		HelpKey:         "f",
		HelpDescription: "forget",
		Description:     "Remove the selected WiFi connection",
	},
	WifiAutoConnect: Binding{
		ViewName:        wifiSavedView,
		Group:           wifiSavedGroup,
		Keys:            []string{"a"},
		HelpKey:         "a",
		HelpDescription: "auto-connect",
		Description:     "Toggle auto-connect on/off for the selected WiFi connection",
	},
	WifiEdit: Binding{
		ViewName:        wifiSavedView,
		Group:           wifiSavedGroup,
		Keys:            []string{"e"},
		HelpKey:         "e",
		HelpDescription: "edit",
		Description:     "Edit a saved connection's settings",
	},
	WifiEditSave: Binding{
		ViewName:        wifiSavedView,
		Group:           wifiSavedGroup,
		Keys:            []string{keyEnter},
		HelpKey:         keyEnter,
		HelpDescription: "save",
		Description:     "Saved the updated settings for a saved connection",
	},

	// WiFi available
	WifiScan: Binding{
		ViewName:        wifiAvailableView,
		Group:           wifiAvailableGroup,
		Keys:            []string{"s"},
		HelpKey:         "s",
		HelpDescription: "Scan",
		Description:     "Scan for nearby WiFi networks",
	},
	WifiConnectAvailable: Binding{
		ViewName:        wifiAvailableView,
		Group:           wifiAvailableGroup,
		Keys:            []string{keyEnter},
		HelpKey:         keyEnter,
		HelpDescription: "connect",
		Description:     "Connect",
	},

	// Info
	CopyInfoField: Binding{
		ViewName:        infoView,
		Group:           infoGroup,
		Keys:            []string{"c"},
		HelpKey:         "c",
		HelpDescription: "copy to clipboard",
		Description:     "Copy the selected info in the info pane to the clipboard",
	},

	// Navigation
	Up: Binding{
		Group:           navGroup,
		Keys:            []string{"k", "up"},
		HelpKey:         "↑",
		HelpDescription: "up",
		Description:     "Move up by one line",
	},
	Down: Binding{
		Group:           navGroup,
		Keys:            []string{"j", "down"},
		HelpKey:         "",
		HelpDescription: "down",
		Description:     "Move down by one line",
	},
	GotoTop: Binding{
		Group:           navGroup,
		Keys:            []string{"t"},
		HelpKey:         "t",
		HelpDescription: "top",
		Description:     "Move/Scroll to top",
	},
	GotoBottom: Binding{
		Group:           navGroup,
		Keys:            []string{"b"},
		HelpKey:         "b",
		HelpDescription: "bottom",
		Description:     "Move/Scroll to bottom",
	},

	// Error modal
	ErrorDismiss: Binding{
		ViewName:        errModalView,
		Group:           errModalGroup,
		Keys:            []string{keyEsc, keyEnter},
		HelpKey:         keyEsc,
		HelpDescription: "dismiss",
		Description:     "Dismiss the error modal",
	},
	ErrorCopy: Binding{
		ViewName:        errModalView,
		Group:           errModalGroup,
		Keys:            []string{"c"},
		HelpKey:         "c",
		HelpDescription: "copy",
		Description:     "Copy the error message",
	},

	// Password input modal
	PasswordInputVisibility: Binding{
		ViewName:        passwordInputView,
		Group:           passwordInputGroup,
		Keys:            []string{"ctrl+t"},
		HelpKey:         "ctrl+t",
		HelpDescription: "hide/show password",
		Description:     "Toggle the password input's hidden state",
	},
	PasswordInputSubmit: Binding{
		ViewName:        passwordInputView,
		Group:           passwordInputGroup,
		Keys:            []string{keyEnter},
		HelpKey:         keyEnter,
		HelpDescription: "submit",
		Description:     "Submit password",
	},

	// Password display modal
	PasswordDisplayVisibility: Binding{
		ViewName:        passwordDisplayView,
		Group:           passwordDisplayGroup,
		Keys:            []string{"s"},
		HelpKey:         "s",
		HelpDescription: "show password",
		Description:     "Show the password for a saved connection",
	},
	PasswordDisplayCopy: Binding{
		ViewName:        passwordDisplayView,
		Group:           passwordDisplayGroup,
		Keys:            []string{"c"},
		HelpKey:         "c",
		HelpDescription: "copy password",
		Description:     "Copy the password of a saved connection (when the modal is open)",
	},
}

// converts a single keybinding to a bubbles keybinding
func (b Binding) ToBubbles() key.Binding {
	return key.NewBinding(
		key.WithKeys(b.Keys...),
		key.WithHelp(b.HelpKey, b.HelpDescription),
	)
}

// converts multiple keybindings to a bubbles keybindings
func ToBubblesBatch(keys []Binding) []key.Binding {
	binds := make([]key.Binding, 0, len(keys))

	for _, k := range keys {
		bind := key.NewBinding(
			key.WithKeys(k.Keys...),
			key.WithHelp(k.HelpKey, k.Description),
		)
		binds = append(binds, bind)
	}

	return binds
}

// Returns all keybindings
func (k Keybindings) All() []Binding {
	return []Binding{
		k.FocusedWifiSaved, k.FocusedWifiAvailable, k.FocusedInfoPane, k.Cancel, k.Quit,
		k.WifiConnectSaved, k.WifiDisconnect, k.WifiForget, k.WifiAutoConnect, k.CopyInfoField,
		k.WifiScan, k.WifiConnectAvailable, k.WifiEdit, k.WifiEditSave, k.Up, k.Down, k.GotoTop,
		k.GotoBottom, k.OpenHelpMenu, k.ErrorCopy, k.ErrorDismiss, k.PasswordInputVisibility,
		k.PasswordInputSubmit, k.PasswordDisplayVisibility, k.PasswordDisplayCopy,
	}
}

// Get all Keybindings and sort them by Group
func (k Keybindings) AllGrouped() []BindingGroup {
	groups := make([]BindingGroup, 0, 6)
	var global BindingGroup
	var wifiSaved BindingGroup
	var wifiAvailable BindingGroup
	var info BindingGroup
	var nav BindingGroup
	var err BindingGroup
	var passwordInput BindingGroup
	var passwordDisplay BindingGroup

	for _, b := range k.All() {
		if b.Group == globalGroup {
			global = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(globalGroup),
			}
		}
		if b.Group == navGroup {
			nav = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(navGroup),
			}
		}
		if b.Group == wifiSavedGroup {
			wifiSaved = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(wifiSavedGroup),
			}
		}
		if b.Group == wifiAvailableGroup {
			wifiAvailable = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(wifiAvailableGroup),
			}
		}
		if b.Group == infoGroup {
			info = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(infoGroup),
			}
		}
		if b.Group == errModalGroup {
			err = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(errModalGroup),
			}
		}
		if b.Group == passwordInputGroup {
			passwordInput = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(passwordInputGroup),
			}
		}
		if b.Group == passwordDisplayGroup {
			passwordDisplay = BindingGroup{
				Title:    b.Group,
				Bindings: k.ByGroup(passwordDisplayGroup),
			}
		}
	}

	groups = append(groups, global)
	groups = append(groups, nav)
	groups = append(groups, wifiSaved)
	groups = append(groups, wifiAvailable)
	groups = append(groups, info)
	groups = append(groups, err)
	groups = append(groups, passwordInput)
	groups = append(groups, passwordDisplay)
	return groups
}

// Get keybindings by ViewName
func (k Keybindings) ByView(viewName string) []Binding {
	var binds []Binding
	for _, b := range k.All() {
		if b.ViewName == viewName {
			binds = append(binds, b)
		}
	}
	return binds
}

// Get keybindings by Group
func (k Keybindings) ByGroup(group string) []Binding {
	var binds []Binding
	for _, kb := range k.All() {
		if kb.Group == group {
			binds = append(binds, kb)
		}
	}
	return binds
}
