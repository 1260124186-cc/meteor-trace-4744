package ingest_test

import (
    "bytes"
    "context"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "example.com/meteortrace/internal/clock"
    "example.com/meteortrace/internal/server"
)

func TestCanceledContextDoesNotPersistPacket(t *testing.T) {
    h := server.NewWithClock(clock.Fixed{Value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)})
    body, _ := json.Marshal(map[string]any{"id":"cancelled","station":"ridge-7","target":"M42","started_at":"2026-01-02T03:04:05Z"})
    createReq := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(body)); createReq.Header.Set("Content-Type", "application/json")
    createRec := httptest.NewRecorder(); h.ServeHTTP(createRec, createReq)
    if createRec.Code != http.StatusCreated { t.Fatalf("create status = %d", createRec.Code) }
    packetBody, _ := json.Marshal(map[string]any{"sequence":1,"sampled_at":"2026-01-02T03:05:05Z","temperature_c":12.5,"signal":0.8,"payload":"ok"})
    ctx, cancel := context.WithCancel(context.Background()); cancel()
    req := httptest.NewRequest(http.MethodPost, "/api/sessions/cancelled/packets", bytes.NewReader(packetBody)).WithContext(ctx); req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder(); h.ServeHTTP(rec, req)
    if rec.Code != http.StatusConflict { t.Fatalf("canceled packet status = %d, body = %s", rec.Code, rec.Body.String()) }
    summary := httptest.NewRecorder(); h.ServeHTTP(summary, httptest.NewRequest(http.MethodGet, "/api/sessions/cancelled/summary", nil))
    if summary.Code != http.StatusOK { t.Fatalf("summary status = %d", summary.Code) }
    var result struct { PacketCount int `json:"packet_count"` }; if err := json.Unmarshal(summary.Body.Bytes(), &result); err != nil { t.Fatal(err) }
    if result.PacketCount != 0 { t.Fatalf("canceled request persisted %d packets", result.PacketCount) }
}
func TestValidContextStillPersistsPacket(t *testing.T) {
    h := server.NewWithClock(clock.Fixed{Value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)})
    body, _ := json.Marshal(map[string]any{"id":"valid","station":"ridge-7","target":"M42","started_at":"2026-01-02T03:04:05Z"})
    req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(body)); req.Header.Set("Content-Type", "application/json"); rec := httptest.NewRecorder(); h.ServeHTTP(rec, req)
    if rec.Code != http.StatusCreated { t.Fatalf("create status = %d", rec.Code) }
}
