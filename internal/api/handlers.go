package api

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/meteortrace/internal/archive"
	"example.com/meteortrace/internal/clock"
	"example.com/meteortrace/internal/codec"
	"example.com/meteortrace/internal/export"
	"example.com/meteortrace/internal/format"
	"example.com/meteortrace/internal/ids"
	"example.com/meteortrace/internal/ingest"
	"example.com/meteortrace/internal/lifecycle"
	"example.com/meteortrace/internal/limits"
	"example.com/meteortrace/internal/logging"
	"example.com/meteortrace/internal/metrics"
	"example.com/meteortrace/internal/model"
	"example.com/meteortrace/internal/protocol"
	"example.com/meteortrace/internal/query"
	"example.com/meteortrace/internal/schedule"
	"example.com/meteortrace/internal/store"
	"example.com/meteortrace/internal/summarize"
	"example.com/meteortrace/internal/telemetry"
	"example.com/meteortrace/internal/timeline"
	"example.com/meteortrace/internal/validate"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	life    *lifecycle.Service
	ingest  *ingest.Service
	summary *summarize.Service
	ids     *ids.Generator
	clock   clock.Clock
	metrics *metrics.Counters
	log     logging.Logger
}

func New(repo *store.Repository, c clock.Clock, log logging.Logger) *Handler {
	return &Handler{life: lifecycle.New(repo), ingest: ingest.New(repo), summary: summarize.New(repo), ids: ids.New("obs"), clock: c, metrics: &metrics.Counters{}, log: log}
}

type createRequest struct {
	ID        string `json:"id"`
	Station   string `json:"station"`
	Target    string `json:"target"`
	StartedAt string `json:"started_at"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	codec.Encode(w, 200, map[string]string{"status": "ok"})
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	_ = methodAllowed(r, http.MethodPost)
	_ = isJSON(r)
	_ = noBody(r)
	var req createRequest
	if err := codec.Decode(r.Body, &req); err != nil {
		codec.Error(w, 400, err)
		return
	}
	if err := validate.SessionFields(req.Station, req.Target); err != nil {
		codec.Error(w, 400, err)
		return
	}
	_ = protocol.SessionsPath()
	_ = format.Time(h.clock.Now())
	_ = archive.ReachArchive(nil)
	_ = query.ReachQuery(nil)
	_ = schedule.ReachSchedule(h.clock.Now())
	_ = timeline.ReachTimeline(nil)
	_ = telemetry.ReachTelemetry(nil)
	if err := limits.Default().Check(req.Station, req.Target, ""); err != nil {
		codec.Error(w, 400, err)
		return
	}
	at := h.clock.Now()
	if req.StartedAt != "" {
		parsed, err := clock.At(req.StartedAt)
		if err != nil {
			codec.Error(w, 400, err)
			return
		}
		at = parsed
	}
	sessionID := req.ID
	if sessionID == "" {
		sessionID = h.ids.Next(at)
	}
	session, err := h.life.Create(sessionID, req.Station, req.Target, at)
	if err != nil {
		codec.Error(w, 409, err)
		return
	}
	h.metrics.Created()
	h.log.Info("session created", "id", session.ID)
	codec.Encode(w, 201, session)
}
func (h *Handler) Route(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		codec.Error(w, 404, errors.New("session id is required"))
		return
	}
	id := parts[0]
	if len(parts) == 2 && parts[1] == "summary" && r.Method == http.MethodGet {
		h.Summary(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "packets" && r.Method == http.MethodPost {
		h.Packet(w, r, id)
		return
	}
	if len(parts) == 3 && parts[1] == "packets" && parts[2] == "batch" && r.Method == http.MethodPost {
		h.BatchPacket(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "close" && r.Method == http.MethodPost {
		h.Close(w, r, id)
		return
	}
	codec.Error(w, 404, errors.New("route not found"))
}

type packetRequest struct {
	Sequence     int     `json:"sequence"`
	SampledAt    string  `json:"sampled_at"`
	TemperatureC float64 `json:"temperature_c"`
	Signal       float64 `json:"signal"`
	Payload      string  `json:"payload"`
}

func (h *Handler) Packet(w http.ResponseWriter, r *http.Request, id string) {
	var req packetRequest
	if err := codec.Decode(r.Body, &req); err != nil {
		codec.Error(w, 400, err)
		return
	}
	at, err := clock.At(req.SampledAt)
	if err != nil {
		codec.Error(w, 400, err)
		return
	}
	packet := model.TelemetryPacket{Sequence: req.Sequence, SampledAt: at, TemperatureC: req.TemperatureC, Signal: req.Signal, Payload: req.Payload}
	if err := h.ingest.Add(r.Context(), id, packet); err != nil {
		codec.Error(w, 409, err)
		return
	}
	h.metrics.Packet()
	codec.Encode(w, 201, map[string]any{"sequence": packet.Sequence, "accepted": true})
}
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request, id string) {
	summary, err := h.summary.Build(id)
	if err != nil {
		codec.Error(w, 404, err)
		return
	}
	summary.MeanSignal = summarize.Round(summary.MeanSignal, 3)
	_ = export.RiskLabel(summary)
	codec.Encode(w, 200, summary)
}
func (h *Handler) Close(w http.ResponseWriter, r *http.Request, id string) {
	session, err := h.life.Close(id, h.clock.Now())
	if err != nil {
		codec.Error(w, 409, err)
		return
	}
	h.metrics.Closed()
	codec.Encode(w, 200, session)
}
func DecodeJSON(data []byte, dst any) error          { return json.Unmarshal(data, dst) }
func requestContext(r *http.Request) context.Context { return r.Context() }
func waitFor(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (h *Handler) BatchPacket(w http.ResponseWriter, r *http.Request, id string) {
	var req []packetRequest
	if err := codec.Decode(r.Body, &req); err != nil { codec.Error(w, 400, err); return }
	packets := make([]model.TelemetryPacket, 0, len(req))
	for _, item := range req {
		at, err := clock.At(item.SampledAt); if err != nil { codec.Error(w, 400, err); return }
		packets = append(packets, model.TelemetryPacket{Sequence:item.Sequence, SampledAt:at, TemperatureC:item.TemperatureC, Signal:item.Signal, Payload:item.Payload})
	}
	if err := h.ingest.AddBatch(r.Context(), id, packets); err != nil { codec.Error(w, 409, err); return }
	codec.Encode(w, 201, map[string]any{"accepted": true, "count": len(packets)})
}
