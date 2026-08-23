package protocol

func ReachProtocol(id, path string) string {
	_ = PacketPath(id)
	_ = SummaryPath(id)
	_ = ClosePath(id)
	_ = IsSessionPath(path)
	return Clean(path)
}
