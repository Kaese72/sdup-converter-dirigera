package sdupdirifera

import (
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
)

func TestGetAllDevicesAndGroupsBuildsRoomMembership(t *testing.T) {
	hub := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/devices" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
			{"id": "bulb-1", "type": "lightbulb", "attributes": {"customName": "Ceiling"}, "room": {"id": "room-a", "name": "Living room"}},
			{"id": "remote-1", "type": "lightController", "attributes": {}, "room": {"id": "room-a", "name": "Living room"}},
			{"id": "blind-1", "type": "blinds", "attributes": {}, "room": {"id": "room-b", "name": "Bedroom"}},
			{"id": "outlet-1", "type": "outlet", "attributes": {}, "room": {"id": "room-a", "name": "Living room"}},
			{"id": "bulb-2", "type": "lightbulb", "attributes": {}},
			{"id": "sensor-1", "type": "motionSensor", "attributes": {}, "room": {"id": "room-c", "name": "Hall"}}
		]`))
	}))
	defer hub.Close()

	host, portString, err := net.SplitHostPort(hub.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(portString)
	target, err := InitSDUPDirigeraTarget(host, "token", port, true)
	if err != nil {
		t.Fatal(err)
	}

	devices, groups, err := target.getAllDevicesAndGroups()
	if err != nil {
		t.Fatalf("getAllDevicesAndGroups returned an error: %v", err)
	}
	if len(devices) != 4 {
		t.Errorf("got %d devices, expected 4 supported ones", len(devices))
	}

	// room-c only holds an unsupported device, so it must not become a group.
	if len(groups) != 2 {
		t.Fatalf("got %d groups, expected 2: %+v", len(groups), groups)
	}
	expected := map[string]struct {
		name    string
		members []string
	}{
		"room-a": {"Living room", []string{"bulb-1", "outlet-1"}},
		"room-b": {"Bedroom", []string{"blind-1"}},
	}
	for _, group := range groups {
		want, ok := expected[group.BridgeIdentifier]
		if !ok {
			t.Errorf("unexpected group %q", group.BridgeIdentifier)
			continue
		}
		if group.Name != want.name {
			t.Errorf("group %q name = %q, expected %q", group.BridgeIdentifier, group.Name, want.name)
		}
		if !slices.Equal(group.DeviceBridgeIdentifiers, want.members) {
			t.Errorf("group %q members = %v, expected %v", group.BridgeIdentifier, group.DeviceBridgeIdentifiers, want.members)
		}
		if len(group.Capabilities) != 0 {
			t.Errorf("group %q has capabilities %v, expected none", group.BridgeIdentifier, group.Capabilities)
		}
	}
}
