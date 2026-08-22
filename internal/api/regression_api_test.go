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

func request(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
    t.Helper()
    var payload *bytes.Reader
    if body == nil { payload = bytes.NewReader(nil) } else { raw, err := json.Marshal(body); if err != nil { t.Fatal(err) }; payload = bytes.NewReader(raw) }
    req := httptest.NewRequest(method, path, payload)
    if body != nil { req.Header.Set("Content-Type", "application/json") }
    rec := httptest.NewRecorder(); h.ServeHTTP(rec, req); return rec
}
func testServer() http.Handler { return server.NewWithClock(clock.Fixed{Value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}) }
func create(t *testing.T, h http.Handler, id string) {
    t.Helper(); rec := request(t, h, http.MethodPost, "/api/sessions", map[string]any{"id": id, "station": "ridge-7", "target": "M42", "started_at": "2026-01-02T03:04:05Z"})
    if rec.Code != http.StatusCreated { t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String()) }
}

func packet(t *testing.T, h http.Handler, id string, seq int) *httptest.ResponseRecorder {
    t.Helper(); return request(t, h, http.MethodPost, "/api/sessions/"+id+"/packets", map[string]any{"sequence": seq, "sampled_at": "2026-01-02T03:05:05Z", "temperature_c": 12.5, "signal": 0.8, "payload": "ok"})
}
func TestDuplicateTelemetrySequenceReturnsConflict(t *testing.T) {
    h := testServer(); create(t, h, "dup-packet")
    if rec := packet(t, h, "dup-packet", 1); rec.Code != http.StatusCreated { t.Fatalf("first packet status = %d", rec.Code) }
    if rec := packet(t, h, "dup-packet", 1); rec.Code != http.StatusConflict { t.Fatalf("duplicate packet status = %d, body = %s", rec.Code, rec.Body.String()) }
    summary := request(t, h, http.MethodGet, "/api/sessions/dup-packet/summary", nil)
    if summary.Code != http.StatusOK { t.Fatalf("summary status = %d", summary.Code) }
    var result struct { PacketCount int `json:"packet_count"` }; if err := json.Unmarshal(summary.Body.Bytes(), &result); err != nil { t.Fatal(err) }
    if result.PacketCount != 1 { t.Fatalf("duplicate request changed packet count to %d", result.PacketCount) }
}
func TestValidTelemetrySequenceRemainsAccepted(t *testing.T) {
    h := testServer(); create(t, h, "valid-packet")
    if rec := packet(t, h, "valid-packet", 1); rec.Code != http.StatusCreated { t.Fatalf("valid packet status = %d", rec.Code) }
}
