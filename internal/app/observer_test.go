package app

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Surigoma/SwitchBotExporter/internal/ble"
	"github.com/Surigoma/SwitchBotExporter/internal/device"
	"github.com/Surigoma/SwitchBotExporter/internal/protocol"
)

func TestObserverRateLimitsWarnings(t *testing.T) {
	var logs bytes.Buffer
	a := App{Logger: slog.New(slog.NewTextHandler(&logs, nil))}
	seen := make(map[string]struct{})
	observe := a.observer(map[string]string{testMAC: "x"}, device.NewStore(time.Minute), seen)
	bad := func(at time.Time) ble.Observation {
		return ble.Observation{Advertisement: protocol.Advertisement{
			MAC: testMAC, ReceivedAt: at,
			Fields: []protocol.ADField{{Type: protocol.ServiceData16, ID: 0xfd3d, Payload: []byte{'T'}}},
		}}
	}
	start := time.Unix(100, 0)
	for _, at := range []time.Time{start, start.Add(500 * time.Millisecond), start.Add(time.Second)} {
		if err := observe(bad(at)); err != nil {
			t.Fatal(err)
		}
	}
	if count := strings.Count(logs.String(), "partially rejected"); count != 2 {
		t.Fatalf("want 2 warnings, got %d:\n%s", count, logs.String())
	}
	if len(seen) != 0 {
		t.Fatalf("rejected advertisement counted as seen: %v", seen)
	}

	other := testAdvertisement()
	other.MAC = "aa:aa:aa:aa:aa:aa"
	if err := observe(other); err != nil {
		t.Fatal(err)
	}
	if err := observe(testAdvertisement()); err != nil {
		t.Fatal(err)
	}
	if _, ok := seen[testMAC]; !ok || len(seen) != 1 {
		t.Fatalf("seen = %v", seen)
	}
}
