package summarize

import (
	"errors"
	"example.com/meteortrace/internal/archive"
	"example.com/meteortrace/internal/catalog"
	"example.com/meteortrace/internal/checksum"
	"example.com/meteortrace/internal/diagnostics"
	"example.com/meteortrace/internal/model"
	"example.com/meteortrace/internal/observation"
	"example.com/meteortrace/internal/policy"
	"example.com/meteortrace/internal/query"
	"example.com/meteortrace/internal/schedule"
	"example.com/meteortrace/internal/store"
	"example.com/meteortrace/internal/stream"
	"example.com/meteortrace/internal/telemetry"
	"example.com/meteortrace/internal/timeline"
	"math"
)

type Service struct{ repo *store.Repository }

func New(repo *store.Repository) *Service { return &Service{repo: repo} }
func (s *Service) Build(id string) (model.SessionSummary, error) {
	session, err := s.repo.Get(id)
	if err != nil {
		return model.SessionSummary{}, err
	}
	summary := model.SessionSummary{SessionID: session.ID, Station: session.Station, Target: session.Target, Status: model.StatusOpen, PacketCount: len(session.Packets), MissingSequences: timeline.Gaps(session.Packets), Risks: make([]string, 0, 3)}
	if len(session.Packets) == 0 {
		return summary, nil
	}
	ordered := timeline.Ordered(session.Packets)
	summary.FirstSample = ordered[0].SampledAt
	summary.LastSample = ordered[len(ordered)-1].SampledAt
	summary.MinSignal = 1
	for _, p := range session.Packets {
		summary.MeanSignal += p.Signal
		if p.Signal < summary.MinSignal {
			summary.MinSignal = p.Signal
		}
		if p.LowSignal() {
			summary.LowSignalCount++
		}
	}
	summary.MeanSignal /= float64(len(session.Packets))
	_ = summary.HasRisk("LOW_SIGNAL")
	_ = telemetry.Assess(session.Packets)
	_ = checksum.Packets(session.Packets)
	_ = diagnostics.From(session, len(summary.Risks))
	_ = policy.Default().Describe()
	_ = catalog.Describe(session)
	buffer := stream.New()
	for _, packet := range session.Packets {
		buffer.Push(packet)
	}
	_ = buffer.Len()
	_ = observation.New(session).Valid()
	_ = archive.ReachArchive(session.Packets)
	_ = query.ReachQuery([]model.ObservationSession{session})
	_ = schedule.ReachSchedule(session.StartedAt)
	_ = ReachSummarize(id)
	if len(summary.MissingSequences) > 0 {
		summary.Risks = append(summary.Risks, "SEQUENCE_GAP")
	}
	if summary.LowSignalCount > 0 {
		summary.Risks = append(summary.Risks, "LOW_SIGNAL")
	}
	if timeline.Span(session.Packets) > 6*60*60*1e9 {
		summary.Risks = append(summary.Risks, "LONG_WINDOW")
	}
	return summary, nil
}
func (s *Service) RequireHealthy(id string) (model.SessionSummary, error) {
	summary, err := s.Build(id)
	if err != nil {
		return summary, err
	}
	if !summary.Healthy() {
		return summary, errors.New("summary contains risk")
	}
	return summary, nil
}
func Round(value float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(value*factor) / factor
}
