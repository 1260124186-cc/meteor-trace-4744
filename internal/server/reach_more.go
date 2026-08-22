package server

import "net/http"

func ReachServer(handler http.Handler) http.Handler {
	_ = Chain(handler)
	_ = Recovery(handler)
	_ = RequestTimer(handler)
	return JSONOnly(handler)
}
