package device

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Surigoma/SwitchBotExporter/internal/protocol"
)

func TestStateMarshalJSON(t *testing.T) {
	now := time.Unix(130, 0)
	store := NewStore(time.Minute)
	rssi := int16(-60)
	if _, err := store.Observe(protocol.Advertisement{
		MAC: "m", RSSI: &rssi, ReceivedAt: now, Fields: []protocol.ADField{service('w', 0, 0x55), outdoor(3)},
	}); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(store.Snapshot()["m"])
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Type     protocol.DeviceType        `json:"type"`
		TypeName string                     `json:"typeStr"`
		RSSI     int16                      `json:"rssi"`
		Update   int64                      `json:"update"`
		Data     map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if got.Type != 'w' || got.TypeName != "SwitchBot Outdoor Meter" || got.RSSI != -60 || got.Update != 130 {
		t.Fatalf("unexpected header: %s", encoded)
	}
	for _, key := range []string{"battery", "temp", "hum", "sequence_num"} {
		if _, ok := got.Data[key]; !ok {
			t.Errorf("missing %q in %s", key, encoded)
		}
	}
	if string(got.Data["battery"]) != "85" || string(got.Data["sequence_num"]) != "3" {
		t.Errorf("unexpected data: %s", encoded)
	}
}

func TestEmptyStateMarshalJSON(t *testing.T) {
	encoded, err := json.Marshal(State{Type: 0})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":0,"typeStr":"Undefined","rssi":-999,"update":-1,"data":{}}`
	if string(encoded) != want {
		t.Fatalf("got %s, want %s", encoded, want)
	}
}

func TestStateMarshalJSONRejectsNonObjectData(t *testing.T) {
	if _, err := json.Marshal(State{Reading: protocol.Reading{Data: 1}}); err == nil {
		t.Fatal("non-object data was encoded")
	}
	if _, err := json.Marshal(State{Reading: protocol.Reading{Data: func() {}}}); err == nil {
		t.Fatal("unencodable data was encoded")
	}
}

func TestExpireDropsPendingFields(t *testing.T) {
	now := time.Unix(100, 0)
	store := NewStore(10 * time.Second)
	if _, err := store.Observe(protocol.Advertisement{MAC: "m", ReceivedAt: now, Fields: []protocol.ADField{outdoor(1)}}); err != nil {
		t.Fatal(err)
	}
	store.Expire(now.Add(5 * time.Second))
	if len(store.pending) != 1 {
		t.Fatalf("fresh field expired: %d", len(store.pending))
	}
	store.Expire(now.Add(10 * time.Second))
	if len(store.pending) != 0 {
		t.Fatalf("stale field kept: %d", len(store.pending))
	}
}
