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
type closedSummaryClock struct{ now time.Time }
func (c closedSummaryClock) Now() time.Time { return c.now }
func TestClosedSessionSummaryReportsClosedStatus(t *testing.T) {
 h := server.NewWithClock(closedSummaryClock{time.Date(2026,1,1,0,0,0,0,time.UTC)})
 c:=httptest.NewRecorder(); r:=httptest.NewRequest(http.MethodPost,"/api/sessions",strings.NewReader(`{"id":"closed-summary","station":"alpha","target":"M42"}`)); r.Header.Set("Content-Type","application/json"); h.ServeHTTP(c,r)
 if c.Code!=201 { t.Fatalf("create status=%d",c.Code) }
 closeRec:=httptest.NewRecorder(); closeReq:=httptest.NewRequest(http.MethodPost,"/api/sessions/closed-summary/close",nil); h.ServeHTTP(closeRec,closeReq); if closeRec.Code!=200 { t.Fatalf("close status=%d body=%s",closeRec.Code,closeRec.Body.String()) }
 sum:=httptest.NewRecorder(); h.ServeHTTP(sum,httptest.NewRequest(http.MethodGet,"/api/sessions/closed-summary/summary",nil)); if sum.Code!=200 { t.Fatalf("summary status=%d",sum.Code) }
 var body struct{ Status string `json:"status"` }; if err:=json.Unmarshal(sum.Body.Bytes(),&body); err!=nil { t.Fatal(err) }; if body.Status!="CLOSED" { t.Fatalf("summary status=%q, want CLOSED",body.Status) }
}
