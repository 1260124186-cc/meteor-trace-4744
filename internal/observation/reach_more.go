package observation

import "time"

func ReachObservationExtra(plan Plan) bool {
	_ = plan.OrderedSteps()
	_ = Extend(plan, time.Hour)
	return plan.Contains("observe")
}
