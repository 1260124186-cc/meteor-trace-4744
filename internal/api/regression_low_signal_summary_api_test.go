package api_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "example.com/meteortrace/internal/clock"
    "example.com/meteortrace/internal/server"
)

func lowSignalRequest(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
    t.Helper()
    raw, err := json.Marshal(body)
    if err != nil { t.Fatal(err) }
    req := httptest.NewRequest(method, path, bytes.NewReader(raw))
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder()
    h.ServeHTTP(rec, req)
    return rec
}

func TestLowSignalSummaryReportsRisk(t *testing.T) {
    h := server.NewWithClock(clock.Fixed{Value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)})
    create := lowSignalRequest(t, h, http.MethodPost, "/api/sessions", map[string]any{
        "id": "low-signal", "station": "ridge-7", "target": "M42",
        "started_at": "2026-01-02T03:04:05Z",
    })
    if create.Code != http.StatusCreated { t.Fatalf("create status=%d body=%s", create.Code, create.Body.String()) }
    packet := lowSignalRequest(t, h, http.MethodPost, "/api/sessions/low-signal/packets", map[string]any{
        "sequence": 1, "sampled_at": "2026-01-02T03:05:05Z",
        "temperature_c": 12.5, "signal": 0.25, "payload": "calibration",
    })
    if packet.Code != http.StatusCreated { t.Fatalf("packet status=%d body=%s", packet.Code, packet.Body.String()) }
    summary := httptest.NewRecorder()
    h.ServeHTTP(summary, httptest.NewRequest(http.MethodGet, "/api/sessions/low-signal/summary", nil))
    if summary.Code != http.StatusOK { t.Fatalf("summary status=%d body=%s", summary.Code, summary.Body.String()) }
    var body struct {
        LowSignalCount int      `json:"low_signal_count"`
        Risks          []string `json:"risks"`
    }
    if err := json.Unmarshal(summary.Body.Bytes(), &body); err != nil { t.Fatal(err) }
    if body.LowSignalCount != 1 { t.Fatalf("low_signal_count=%d, want 1", body.LowSignalCount) }
    found := false
    for _, risk := range body.Risks { if risk == "LOW_SIGNAL" { found = true } }
    if !found { t.Fatalf("risks=%v, want LOW_SIGNAL", body.Risks) }
}
