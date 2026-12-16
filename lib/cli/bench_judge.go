package cli

import (
	"encoding/json"
	"fmt"
	"io"
)

type BenchResult struct {
	Condition    string `json:"condition"`
	Resolved     int    `json:"resolved"`
	Total        int    `json:"total"`
	DupBlocked   int    `json:"dup_blocked"`
	VaultRows    int    `json:"vault_rows"`
	Bytes        int    `json:"bytes"`
	StaleRecalls int    `json:"stale_recalls"`
}

func judgeBench(logs []ConditionLog) BenchResult {
	var r BenchResult
	for _, l := range logs {
		if r.Condition == "" {
			r.Condition = l.Condition
		}
		r.DupBlocked += l.DupBlocked
		r.VaultRows += l.VaultRows
		r.Bytes += l.Bytes
		r.StaleRecalls += l.StaleRecalls
		for _, missed := range l.MissedIDs {
			r.Total++
			if len(missed) == 0 {
				r.Resolved++
			}
		}
	}
	return r
}

func renderBench(r BenchResult, text bool, w io.Writer) {
	if text {
		fmt.Fprintf(w, "%s\tresolved %d/%d\tdup %d\tvault %d\tbytes %d\tstale %d\n",
			r.Condition, r.Resolved, r.Total, r.DupBlocked, r.VaultRows, r.Bytes, r.StaleRecalls)
		return
	}
	b, err := json.Marshal(r)
	if err != nil {
		return
	}
	fmt.Fprintln(w, string(b))
}
