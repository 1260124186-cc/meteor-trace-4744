package observation

import (
	"example.com/meteortrace/internal/model"
	"sort"
	"time"
)

type Plan struct {
	SessionID string
	Starts    time.Time
	Ends      time.Time
	Steps     []string
}

func New(session model.ObservationSession) Plan {
	return Plan{SessionID: session.ID, Starts: session.StartedAt, Ends: session.StartedAt.Add(6 * time.Hour), Steps: []string{"calibrate", "observe", "review"}}
}
func (p Plan) Valid() bool { return p.SessionID != "" && p.Ends.After(p.Starts) && len(p.Steps) > 0 }
func (p Plan) Contains(step string) bool {
	for _, item := range p.Steps {
		if item == step {
			return true
		}
	}
	return false
}
func (p Plan) OrderedSteps() []string {
	out := append([]string(nil), p.Steps...)
	sort.Strings(out)
	return out
}
func Extend(p Plan, d time.Duration) Plan { p.Ends = p.Ends.Add(d); return p }
