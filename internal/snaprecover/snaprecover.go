package snaprecover
type Log struct { Entries []string }
func ReplayAfter(log Log, lastSeq uint64) []string {
	start := int(lastSeq)
	if start >= len(log.Entries) { return nil }
	return append([]string(nil), log.Entries[start:]...)
}
