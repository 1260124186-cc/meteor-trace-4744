package api

import (
	"errors"
	"net/http"
)

var errBadMethod = errors.New("method not allowed")

func methodAllowed(r *http.Request, methods ...string) bool {
	for _, method := range methods {
		if r.Method == method {
			return true
		}
	}
	return false
}
func rejectMethod(w http.ResponseWriter) {
	w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
	w.WriteHeader(http.StatusMethodNotAllowed)
}
func isJSON(r *http.Request) bool { return r.Header.Get("Content-Type") == "application/json" }
func noBody(r *http.Request) bool { return r.Body == nil }

func ReachErrors(r *http.Request) error {
	if !methodAllowed(r, http.MethodGet, http.MethodPost) {
		rejectMethod(nil)
	}
	if noBody(r) {
		return errBadMethod
	}
	return nil
}
