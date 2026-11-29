package protocol

import (
	"math"
	"reflect"
	"testing"
)

func TestIsSwitchBot(t *testing.T) {
	cases := []struct {
		field ADField
		want  bool
	}{
		{ADField{Type: ServiceData16, ID: 0xfd3d}, true},
		{ADField{Type: ServiceData16, ID: 0x0d00}, true},
		{ADField{Type: ServiceData16, ID: 0x0969}, false},
		{ADField{Type: ManufacturerData, ID: 0x0969}, true},
		{ADField{Type: ManufacturerData, ID: 0x0059}, true},
		{ADField{Type: ManufacturerData, ID: 0xfd3d}, false},
		{ADField{Type: 0x20, ID: 0xfd3d}, false},
	}
	for _, c := range cases {
		if got := c.field.IsSwitchBot(); got != c.want {
			t.Errorf("%+v.IsSwitchBot() = %v, want %v", c.field, got, c.want)
		}
	}
}

func TestReadingEmpty(t *testing.T) {
	battery := uint8(1)
	if !(Reading{}).Empty() {
		t.Error("zero reading is not empty")
	}
	if (Reading{Battery: &battery}).Empty() || (Reading{Data: 0}).Empty() {
		t.Error("non-empty reading reported empty")
	}
}

func TestHelpers(t *testing.T) {
	if r := BatteryReading([]byte{0, 0, 0xe4}); *r.Battery != 0x64 || r.Data != nil {
		t.Errorf("BatteryReading = %+v", r)
	}
	if Choice(false, "a", "b") != "a" || Choice(true, "a", "b") != "b" {
		t.Error("Choice")
	}
	if Motion(true) != "Someone is moving" || Motion(false) != "No one moves" {
		t.Error("Motion")
	}
	if got := Groups(0b1010); !reflect.DeepEqual(got, []string{"B", "D"}) {
		t.Errorf("Groups = %v", got)
	}
	if got := Groups(0); len(got) != 0 {
		t.Errorf("Groups(0) = %v", got)
	}
	if ExtendedTime([]byte{0x01, 0x02}, false) != 0x0102 || ExtendedTime([]byte{0x01, 0x02}, true) != 0x10102 {
		t.Error("ExtendedTime")
	}
}

func TestDecodeClimate(t *testing.T) {
	cases := []struct {
		fraction, whole, humidity uint8
		want                      Climate
	}{
		{0x05, 0x80 | 21, 45, Climate{21.5, 45}},
		{0x03, 2, 0x80 | 50, Climate{(-2.3 - 32) / 1.8, 50}},
		{0x00, 0x80 | 77, 0x80 | 10, Climate{25, 10}},
	}
	for _, c := range cases {
		got := DecodeClimate(c.fraction, c.whole, c.humidity)
		if math.Abs(got.Temperature-c.want.Temperature) > 1e-9 || got.Humidity != c.want.Humidity {
			t.Errorf("DecodeClimate(%#x, %#x, %#x) = %+v, want %+v", c.fraction, c.whole, c.humidity, got, c.want)
		}
	}
}

func TestNetwork(t *testing.T) {
	cases := map[uint8]string{
		0x00: "wifi connecting",
		0x1f: "iot connecting",
		0x20: "iot connected",
		0x30: "Undefined",
		0xf0: "Undefined",
	}
	for value, want := range cases {
		if got := Network(value); got != want {
			t.Errorf("Network(%#x) = %q, want %q", value, got, want)
		}
	}
}
