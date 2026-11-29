package ble

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestValidAdapterName(t *testing.T) {
	for name, want := range map[string]bool{"hci0": true, "hci12": true, "hci": false, "hci0a": false, "/org/bluez/hci0": false, "": false} {
		if got := ValidAdapterName(name); got != want {
			t.Errorf("ValidAdapterName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestNormalizeMAC(t *testing.T) {
	cases := map[string]string{
		"AA:BB:CC:DD:EE:FF":       "aa:bb:cc:dd:ee:ff",
		"aa-bb-cc-dd-ee-ff":       "aa:bb:cc:dd:ee:ff",
		"00:11:22:33:44:55:66:77": "",
		"not a mac":               "",
		"":                        "",
	}
	for input, want := range cases {
		got, ok := NormalizeMAC(input)
		if got != want || ok != (want != "") {
			t.Errorf("NormalizeMAC(%q) = %q, %v; want %q", input, got, ok, want)
		}
	}
}

func TestHandleIgnoresAndTracksSignals(t *testing.T) {
	adapter := dbus.ObjectPath("/org/bluez/hci0")
	path := adapter + "/dev_00_11_22_33_44_55"
	other := dbus.ObjectPath("/org/bluez/hci1/dev_00_11_22_33_44_66")
	owner := ":1.2"
	tracker := tracker{adapter: adapter, devices: map[dbus.ObjectPath]device{path: {mac: "00:11:22:33:44:55", adapter: adapter}}}
	var emitted []Observation
	emit := func(o Observation) error {
		emitted = append(emitted, o)
		return nil
	}
	handle := func(signal *dbus.Signal) error {
		t.Helper()
		return tracker.handle(t.Context(), nil, owner, queuedSignal{signal: signal}, emit)
	}
	changed := propertiesInterface + ".PropertiesChanged"

	ignored := []*dbus.Signal{
		// Another service losing its owner is irrelevant.
		{Sender: busInterface, Name: busInterface + ".NameOwnerChanged", Body: []any{"org.example", owner, ""}},
		{Sender: owner, Name: "org.example.Unknown"},
		{Sender: owner, Name: objectManager + ".InterfacesAdded", Body: []any{"bad"}},
		{Sender: owner, Name: objectManager + ".InterfacesRemoved", Body: []any{"bad"}},
		{Sender: owner, Name: changed, Body: []any{"bad"}},
		// Adapter property changes other than power are not failures.
		{Sender: owner, Path: adapter, Name: changed, Body: []any{adapterInterface, properties{"Powered": dbus.MakeVariant(true)}, []string{"Discovering"}}},
		// Devices on another adapter and non-device interfaces are skipped.
		{Sender: owner, Path: other, Name: changed, Body: []any{deviceInterface, properties{"RSSI": dbus.MakeVariant(int16(-1))}, []string{}}},
		{Sender: owner, Path: path, Name: changed, Body: []any{"org.bluez.MediaControl1", properties{"Connected": dbus.MakeVariant(true)}, []string{}}},
		// Empty notifications are dropped before observation.
		{Sender: owner, Path: path, Name: changed, Body: []any{deviceInterface, properties{}, []string{}}},
		// InterfacesAdded without Device1 has no fields.
		{Sender: owner, Name: objectManager + ".InterfacesAdded", Body: []any{path, map[string]properties{adapterInterface: {}}}},
	}
	for _, signal := range ignored {
		if err := handle(signal); err != nil {
			t.Errorf("%s: %v", signal.Name, err)
		}
	}
	if len(emitted) != 0 {
		t.Fatalf("ignored signals emitted observations: %+v", emitted)
	}

	if err := handle(&dbus.Signal{Sender: owner, Path: path, Name: changed, Body: []any{deviceInterface, properties{"RSSI": dbus.MakeVariant(int16(-42))}, []string{}}}); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 1 || emitted[0].Source != "propertiesChanged" || *emitted[0].RSSI != -42 {
		t.Fatalf("known device change: %+v", emitted)
	}

	if err := handle(&dbus.Signal{Sender: owner, Name: objectManager + ".InterfacesRemoved", Body: []any{path, []string{deviceInterface}}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := tracker.devices[path]; ok {
		t.Fatal("removed device is still tracked")
	}

	invalidated := &dbus.Signal{Sender: owner, Path: adapter, Name: changed, Body: []any{adapterInterface, properties{}, []string{"Powered"}}}
	if err := handle(invalidated); err == nil {
		t.Fatal("power invalidation was ignored")
	}
}
