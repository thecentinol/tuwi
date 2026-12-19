package wifi

import (
	"slices"

	godbus "github.com/godbus/dbus/v5"

	nm "github.com/thecentinol/tuwi/internal/networkmanager"
	"github.com/thecentinol/tuwi/internal/service"
)

type State struct {
	Saved     []nm.ConnectionSettings
	Available []nm.AccessPointProperties

	Nearby           []nm.NearbyConnection
	ActiveConnection nm.ActiveConnectionProperties

	Scanning bool
	Error    error
}

func (s *State) SetSaved(connections []nm.ConnectionSettings) {
	s.Saved = connections
	s.RefreshNearby()
}

func (s *State) AddSaved(conn nm.ConnectionSettings) {
	s.Saved = append(s.Saved, conn)
	s.RefreshNearby()
}

func (s *State) UpdateSaved(conn nm.ConnectionSettings) {
	for i := range s.Saved {
		if s.Saved[i].ConnectionPath == conn.ConnectionPath {
			s.Saved[i] = conn
			break
		}
	}
	s.RefreshNearby()
}

// when a ConnectionRemovedMsg is received, this function is used to
// remove the selected connection from the SavedConnection (networks) slice.
func (s *State) RemoveSaved(path godbus.ObjectPath) {
	result := slices.DeleteFunc(s.Saved, func(sc nm.ConnectionSettings) bool {
		return path == sc.ConnectionPath
	})
	s.Saved = result
	s.RefreshNearby()
}

func (s *State) SetAvailable(networks []nm.AccessPointProperties) {
	s.Available = networks
	s.RefreshNearby()
}

func (s *State) AddAvailable(ap nm.AccessPointProperties) {
	savedBSSIDs := make(map[string]struct{})
	for _, nearby := range s.Saved {
		for _, bssid := range nearby.BSSIDs {
			savedBSSIDs[bssid] = struct{}{}
		}
	}

	if _, ok := savedBSSIDs[ap.BSSID]; !ok {
		s.Available = append(s.Available, ap)
	}

	s.RefreshNearby()
}

func (s *State) RemoveAvailable(apPath godbus.ObjectPath) {
	result := slices.DeleteFunc(s.Available, func(ap nm.AccessPointProperties) bool {
		return apPath == ap.APPath
	})
	s.Available = result
	s.RefreshNearby()
}

func (s *State) RefreshNearby() {
	s.Nearby = service.DisplaySavedConnections(
		s.Saved, s.Available,
	)
}

func (s *State) SetActiveConnection(activeConnection nm.ActiveConnectionProperties) {
	s.ActiveConnection = activeConnection
}

func (s *State) ClearActiveConnection() {
	s.ActiveConnection = nm.ActiveConnectionProperties{}
}

func (s *State) SetScanning(scanning bool) {
	s.Scanning = scanning
}

func (s *State) SetError(err error) {
	s.Error = err
}
