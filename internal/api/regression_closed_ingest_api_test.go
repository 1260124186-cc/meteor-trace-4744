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
type closedIngestClock struct{ now time.Time }
func (c closedIngestClock) Now() time.Time { return c.now }
func TestClosedSessionRejectsTelemetry(t *testing.T) {
 h:=server.NewWithClock(closedIngestClock{time.Date(2026,1,1,0,0,0,0,time.UTC)})
 c:=httptest.NewRecorder(); r:=httptest.NewRequest(http.MethodPost,"/api/sessions",strings.NewReader(`{"id":"closed-ingest","station":"alpha","target":"M42"}`)); r.Header.Set("Content-Type","application/json"); h.ServeHTTP(c,r); if c.Code!=201 { t.Fatalf("create status=%d",c.Code) }
 closeRec:=httptest.NewRecorder(); h.ServeHTTP(closeRec,httptest.NewRequest(http.MethodPost,"/api/sessions/closed-ingest/close",nil)); if closeRec.Code!=200 { t.Fatalf("close status=%d",closeRec.Code) }
 p:=httptest.NewRecorder(); req:=httptest.NewRequest(http.MethodPost,"/api/sessions/closed-ingest/packets",strings.NewReader(`{"sequence":1,"sampled_at":"2026-01-01T00:00:01Z","signal":0.8}`)); req.Header.Set("Content-Type","application/json"); h.ServeHTTP(p,req); if p.Code==201 { t.Fatalf("closed session accepted telemetry") }
 sum:=httptest.NewRecorder(); h.ServeHTTP(sum,httptest.NewRequest(http.MethodGet,"/api/sessions/closed-ingest/summary",nil)); var body struct{ PacketCount int `json:"packet_count"` }; if err:=json.Unmarshal(sum.Body.Bytes(),&body); err!=nil { t.Fatal(err) }; if body.PacketCount!=0 { t.Fatalf("closed session persisted %d packets",body.PacketCount) }
}
