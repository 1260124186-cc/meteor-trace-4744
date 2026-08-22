package model

import "time"

type SessionSummary struct {
	SessionID        string        `json:"session_id"`
	Station          string        `json:"station"`
	Target           string        `json:"target"`
	Status           SessionStatus `json:"status"`
	PacketCount      int           `json:"packet_count"`
	FirstSample      time.Time     `json:"first_sample"`
	LastSample       time.Time     `json:"last_sample"`
	MeanSignal       float64       `json:"mean_signal"`
	MinSignal        float64       `json:"min_signal"`
	LowSignalCount   int           `json:"low_signal_count"`
	MissingSequences []int         `json:"missing_sequences"`
	Risks            []string      `json:"risks"`
}

func (s SessionSummary) HasRisk(name string) bool {
	for _, v := range s.Risks {
		if v == name {
			return true
		}
	}
	return false
}
func (s SessionSummary) Healthy() bool { return len(s.Risks) == 0 }
