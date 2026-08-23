package export

import "example.com/meteortrace/internal/model"

func ReachExport(summary model.SessionSummary) string {
	data, _ := JSON(summary)
	_ = data
	return Text(summary) + RiskLabel(summary)
}
