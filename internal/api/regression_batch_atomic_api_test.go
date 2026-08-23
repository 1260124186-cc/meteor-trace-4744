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
type atomicBatchClock struct{ now time.Time }
func (c atomicBatchClock) Now() time.Time { return c.now }
func TestInvalidBatchDoesNotPersistEarlierPackets(t *testing.T) {
 h:=server.NewWithClock(atomicBatchClock{time.Date(2026,1,1,0,0,0,0,time.UTC)})
 c:=httptest.NewRecorder(); r:=httptest.NewRequest(http.MethodPost,"/api/sessions",strings.NewReader(`{"id":"atomic-batch","station":"alpha","target":"M42"}`)); r.Header.Set("Content-Type","application/json"); h.ServeHTTP(c,r); if c.Code!=201 { t.Fatalf("create status=%d",c.Code) }
 b:=httptest.NewRecorder(); req:=httptest.NewRequest(http.MethodPost,"/api/sessions/atomic-batch/packets/batch",strings.NewReader(`[{"sequence":1,"sampled_at":"2026-01-01T00:00:01Z","signal":0.8},{"sequence":0,"sampled_at":"2026-01-01T00:00:02Z","signal":0.8}]`)); req.Header.Set("Content-Type","application/json"); h.ServeHTTP(b,req); if b.Code != http.StatusConflict { t.Fatalf("invalid batch status=%d, want %d", b.Code, http.StatusConflict) }
 sum:=httptest.NewRecorder(); h.ServeHTTP(sum,httptest.NewRequest(http.MethodGet,"/api/sessions/atomic-batch/summary",nil)); var body struct{ PacketCount int `json:"packet_count"` }; if err:=json.Unmarshal(sum.Body.Bytes(),&body); err!=nil { t.Fatal(err) }; if body.PacketCount!=0 { t.Fatalf("partial batch persisted %d packets",body.PacketCount) }
}
