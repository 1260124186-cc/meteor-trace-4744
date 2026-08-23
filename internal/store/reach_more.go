package store

import "example.com/meteortrace/internal/model"

func ReachStore(session model.ObservationSession, repo *Repository) bool {
	clone := CloneSession(session)
	ReplacePackets(&clone, session.Packets)
	_ = SessionState(clone)
	_ = HasSequence(clone, 1)
	_ = repo.IDs()
	return true
}
