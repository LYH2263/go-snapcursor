package snaprecover_test
import ("testing"; "github.com/LYH2263/go-snapcursor/internal/snaprecover")
func TestReplayAfterSnapshot(t *testing.T) {
	log := snaprecover.Log{Entries: []string{"a","b","c"}}
	got := snaprecover.ReplayAfter(log, 1)
	if len(got) != 2 || got[0] != "b" { t.Fatalf("got=%v", got) }
}
