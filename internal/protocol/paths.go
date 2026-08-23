package protocol

import (
	"fmt"
	"net/url"
	"strings"
)

const HealthPath = "/healthz"

func SessionsPath() string        { return "/api/sessions" }
func PacketPath(id string) string { return fmt.Sprintf("/api/sessions/%s/packets", url.PathEscape(id)) }
func SummaryPath(id string) string {
	return fmt.Sprintf("/api/sessions/%s/summary", url.PathEscape(id))
}
func ClosePath(id string) string     { return fmt.Sprintf("/api/sessions/%s/close", url.PathEscape(id)) }
func IsSessionPath(path string) bool { return strings.HasPrefix(path, SessionsPath()) }
func Clean(path string) string {
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}
	return path
}

func BatchPacketPath(id string) string { return fmt.Sprintf("/api/sessions/%s/packets/batch", url.PathEscape(id)) }
