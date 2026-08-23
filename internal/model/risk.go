package model

import "sort"

type Risk struct {
	Name     string
	Severity int
	Detail   string
}

func RankRisks(names []string) []Risk {
	out := make([]Risk, 0, len(names))
	for _, name := range names {
		severity := 2
		if name == "SEQUENCE_GAP" {
			severity = 3
		}
		if name == "LOW_SIGNAL" {
			severity = 1
		}
		out = append(out, Risk{Name: name, Severity: severity, Detail: detailFor(name)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Severity > out[j].Severity })
	return out
}
func detailFor(name string) string {
	switch name {
	case "SEQUENCE_GAP":
		return "packet sequence has missing values"
	case "LOW_SIGNAL":
		return "signal is below operating threshold"
	case "LONG_WINDOW":
		return "observation window is unusually long"
	default:
		return "unknown observation risk"
	}
}
func RiskNames(risks []Risk) []string {
	out := make([]string, 0, len(risks))
	for _, r := range risks {
		out = append(out, r.Name)
	}
	return out
}
