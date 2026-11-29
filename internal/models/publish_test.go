package models_test

import (
	"testing"

	"github.com/Surigoma/SwitchBotExporter/internal/models"
	"github.com/Surigoma/SwitchBotExporter/internal/models/outdoormeter"
	"github.com/Surigoma/SwitchBotExporter/internal/protocol"
)

type recorder struct{ gauges map[string]float64 }

func (r *recorder) Gauge(suffix string, value float64) { r.gauges[suffix] = value }
func (r *recorder) Enum(string, string, ...string)     {}

func TestPublishChecksDataType(t *testing.T) {
	definition, ok := models.Lookup('w')
	if !ok || definition.Publish == nil {
		t.Fatal("outdoor meter has no publisher")
	}
	out := &recorder{gauges: map[string]float64{}}
	definition.Publish(out, "not an outdoor meter")
	if len(out.gauges) != 0 {
		t.Fatalf("published mismatched data: %v", out.gauges)
	}
	definition.Publish(out, outdoormeter.OutdoorMeter{Climate: protocol.Climate{Temperature: 20.5, Humidity: 40}})
	if out.gauges["_temp"] != 20.5 || out.gauges["_humid"] != 40 {
		t.Fatalf("unexpected gauges: %v", out.gauges)
	}
}
