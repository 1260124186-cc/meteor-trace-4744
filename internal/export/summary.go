package export

import (
	"encoding/json"
	"example.com/meteortrace/internal/model"
	"fmt"
)

func JSON(summary model.SessionSummary) ([]byte, error) { return json.Marshal(summary) }
func Text(summary model.SessionSummary) string {
	return fmt.Sprintf("%s %s packets=%d mean_signal=%.3f risks=%v", summary.SessionID, summary.Status, summary.PacketCount, summary.MeanSignal, summary.Risks)
}
func RiskLabel(summary model.SessionSummary) string {
	if summary.Healthy() {
		return "HEALTHY"
	}
	return "ATTENTION"
}
