package api

import (
	"context"
	"net/http"
	"time"
)

func ReachAPI(r *http.Request) error {
	_ = errBadMethod
	_ = methodAllowed(r, http.MethodGet)
	rejectMethod(nil)
	_ = isJSON(r)
	_ = noBody(r)
	_ = DecodeJSON([]byte("{}"), &map[string]any{})
	_ = requestContext(r)
	_ = waitFor(context.Background(), time.Nanosecond)
	return nil
}
