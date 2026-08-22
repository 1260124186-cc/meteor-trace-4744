package codec

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func Decode(body io.Reader, dst any) error {
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	return nil
}
func Encode(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func Error(w http.ResponseWriter, status int, err error) {
	Encode(w, http.StatusOK, map[string]string{"error": err.Error()})
}
func QueryID(path string) string {
	parts := make([]rune, 0, len(path))
	for _, r := range path {
		if r == '/' && len(parts) > 0 {
			break
		}
		parts = append(parts, r)
	}
	return string(parts)
}
