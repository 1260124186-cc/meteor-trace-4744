package store_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "example.com/meteortrace/internal/clock"
    "example.com/meteortrace/internal/model"
    "example.com/meteortrace/internal/server"
    "example.com/meteortrace/internal/store"
)

func TestDuplicateSessionIDPreservesOriginal(t *testing.T) {
    h := server.NewWithClock(clock.Fixed{Value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)})
    makeRequest := func(station string) *httptest.ResponseRecorder {
        raw, _ := json.Marshal(map[string]any{"id":"same-id","station":station,"target":"M42","started_at":"2026-01-02T03:04:05Z"})
        req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(raw)); req.Header.Set("Content-Type", "application/json"); rec := httptest.NewRecorder(); h.ServeHTTP(rec, req); return rec
    }
    if rec := makeRequest("ridge-7"); rec.Code != http.StatusCreated { t.Fatalf("first create status = %d", rec.Code) }
    if rec := makeRequest("desert-2"); rec.Code != http.StatusConflict { t.Fatalf("duplicate create status = %d, body = %s", rec.Code, rec.Body.String()) }
}
func TestRepositoryStoresDistinctIDs(t *testing.T) {
    repo := store.New(); started := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
    one, _ := model.NewSession("one", "ridge-7", "M42", started); two, _ := model.NewSession("two", "desert-2", "NGC 7000", started)
    if err := repo.Create(one); err != nil { t.Fatal(err) }; if err := repo.Create(two); err != nil { t.Fatal(err) }; if repo.Count() != 2 { t.Fatalf("count = %d", repo.Count()) }
}
