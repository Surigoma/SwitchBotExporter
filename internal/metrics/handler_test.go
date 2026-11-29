package metrics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlerServesMetrics(t *testing.T) {
	exporter := New()
	start := time.Unix(100, 0)
	exporter.RecordScan(start, start.Add(time.Second), nil, 3)

	recorder := httptest.NewRecorder()
	exporter.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d", recorder.Code)
	}
	body, err := io.ReadAll(recorder.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"switchbot_devices_seen 3", "switchbot_scan_success 1"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("missing %q in response", want)
		}
	}
}
