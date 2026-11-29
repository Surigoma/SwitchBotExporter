package app

import (
	"reflect"
	"testing"
	"time"

	"github.com/Surigoma/SwitchBotExporter/internal/ble"
	"github.com/Surigoma/SwitchBotExporter/internal/protocol"
)

func TestServiceADType(t *testing.T) {
	cases := map[string]uint8{
		"0000FD3D-0000-1000-8000-00805F9B34FB": protocol.ServiceData16,
		"1234fd3d-0000-1000-8000-00805f9b34fb": 0x20,
		"12345678-1234-1234-1234-123456789abc": 0x21,
		"fd3d-0000-1000-8000-00805f9b34fb":     0x21,
	}
	for uuid, want := range cases {
		if got := serviceADType(uuid); got != want {
			t.Errorf("serviceADType(%q) = %#x, want %#x", uuid, got, want)
		}
	}
}

func TestToRawObservationSortsFields(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("JST", 9*3600))
	obs := ble.Observation{
		Advertisement: protocol.Advertisement{MAC: testMAC, ReceivedAt: at},
		ServiceData: map[string]string{
			"12345678-1234-1234-1234-123456789abc": "03",
			"0000fd3d-0000-1000-8000-00805f9b34fb": "02",
			"00000d00-0000-1000-8000-00805f9b34fb": "01",
		},
		ManufacturerData: map[string]string{"0969": "05", "0059": "04"},
	}
	got := toRawObservation(obs)
	want := []rawField{
		{protocol.ServiceData16, "00000d00-0000-1000-8000-00805f9b34fb", "01"},
		{protocol.ServiceData16, "0000fd3d-0000-1000-8000-00805f9b34fb", "02"},
		{0x21, "12345678-1234-1234-1234-123456789abc", "03"},
		{protocol.ManufacturerData, "0059", "04"},
		{protocol.ManufacturerData, "0969", "05"},
	}
	if !reflect.DeepEqual(got.Fields, want) {
		t.Fatalf("fields = %+v", got.Fields)
	}
	if got.MAC != testMAC || got.ReceivedAt.Location() != time.UTC || !got.ReceivedAt.Equal(at) {
		t.Fatalf("header = %+v", got)
	}
}
