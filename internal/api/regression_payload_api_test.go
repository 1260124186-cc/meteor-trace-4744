package api_test

import (
	"encoding/json"
	"example.com/meteortrace/internal/server"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type payloadClock struct{ now time.Time }

func (c payloadClock) Now() time.Time { return c.now }
func TestAcceptedTelemetryPayloadSurvivesClose(t *testing.T) {
	h := server.NewWithClock(payloadClock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	c := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/sessions", strings.NewReader(`{"id":"payload-session","station":"alpha","target":"M42"}`))
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(c, r)
	if c.Code != 201 {
		t.Fatalf("create status=%d", c.Code)
	}
	p := httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodPost, "/api/sessions/payload-session/packets", strings.NewReader(`{"sequence":1,"sampled_at":"2026-01-01T00:00:01Z","signal":0.8,"temperature_c":3,"payload":"calibration-ok"}`))
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(p, r)
	if p.Code != 201 {
		t.Fatalf("packet status=%d body=%s", p.Code, p.Body.String())
	}
	cl := httptest.NewRecorder()
	h.ServeHTTP(cl, httptest.NewRequest(http.MethodPost, "/api/sessions/payload-session/close", nil))
	if cl.Code != 200 {
		t.Fatalf("close status=%d", cl.Code)
	}
	var body struct {
		Packets []struct {
			Payload string `json:"payload"`
		} `json:"packets"`
	}
	if err := json.Unmarshal(cl.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Packets) != 1 || body.Packets[0].Payload != "calibration-ok" {
		t.Fatalf("payload was not preserved: %s", cl.Body.String())
	}
}
