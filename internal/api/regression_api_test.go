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

func TestRepeatedCloseReturnsConflict(t *testing.T) {
    h := testServer(); create(t, h, "close-twice")
    first := request(t, h, http.MethodPost, "/api/sessions/close-twice/close", nil)
    if first.Code != http.StatusOK { t.Fatalf("first close status = %d", first.Code) }
    second := request(t, h, http.MethodPost, "/api/sessions/close-twice/close", nil)
    if second.Code != http.StatusConflict { t.Fatalf("second close status = %d, body = %s", second.Code, second.Body.String()) }
}
func TestFirstCloseStillSucceeds(t *testing.T) {
    h := testServer(); create(t, h, "close-once")
    rec := request(t, h, http.MethodPost, "/api/sessions/close-once/close", nil)
    if rec.Code != http.StatusOK { t.Fatalf("first close status = %d", rec.Code) }
}
