package summarize

func ReachSummarizeExtra(service *Service, id string) bool {
	_, _ = service.RequireHealthy(id)
	return ReachSummarize(id) != ""
}
