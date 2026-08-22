package diagnostics

import "example.com/meteortrace/internal/model"

func ReachDiagnostics(session model.ObservationSession) bool {
	state := From(session, 0)
	return !state.ReadyForClose() || state.Empty() || state.String() != ""
}
