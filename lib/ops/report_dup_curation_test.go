package ops

import (
	"testing"
)

func TestReportDayDupCuration(t *testing.T) {
	_, today := v1200Today()
	s := &v1200Store{daily: map[string]string{
		"daily:dup_curation:" + today: "4",
		"daily:dup_pattern:" + today:  "2",
	}}
	m := runReportV1200(t, s, "--days", "1")
	days, ok := m["days"].([]any)
	if !ok || len(days) != 1 {
		t.Fatalf("days=%v, want 1 row", m["days"])
	}
	d := days[0].(map[string]any)
	numEq(t, "days[0].dup_curation", d["dup_curation"], 4)
	numEq(t, "days[0].dup_pattern", d["dup_pattern"], 2)

	numEq(t, "days[0].dup_gap", d["dup_gap"], 0)
}
