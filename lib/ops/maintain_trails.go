package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

type readTrailStore interface {
	ReadTrailPairs(ctx context.Context, minSessions int) ([]db.ReadTrail, error)
}

var landReadTrailCandidate = knowledge.LandReadTrailCandidate

type readTrailPair struct {
	A        int    `json:"a"`
	B        int    `json:"b"`
	TopicA   string `json:"topic_a"`
	TopicB   string `json:"topic_b"`
	Sessions int    `json:"sessions"`
}

func maintainRunReadTrails(ctx context.Context, r *maintainRequest, stdout io.Writer) int {
	clusterMin := store.DefaultThresholds().CurationClusterMin
	if th, err := wire.LoadThresholds(ctx, r.ms); err == nil && th.CurationClusterMin != 0 {
		clusterMin = th.CurationClusterMin
	}
	var pairs []readTrailPair
	if clusterMin > 0 {
		if rs, ok := r.ms.(readTrailStore); ok {
			tp, terr := rs.ReadTrailPairs(ctx, clusterMin)
			if terr != nil {
				fmt.Fprintf(os.Stderr, "[flint] read trail pairs: %v\n", terr)
			} else {
				pairs = make([]readTrailPair, 0, len(tp))
				for _, p := range tp {
					pairs = append(pairs, readTrailPair{A: p.A, B: p.B, TopicA: p.TopicA, TopicB: p.TopicB, Sessions: p.Sessions})
					if p.Sessions >= clusterMin {
						if _, lerr := landReadTrailCandidate(ctx, r.ms, map[string]any{
							"a":        p.A,
							"b":        p.B,
							"topic_a":  p.TopicA,
							"topic_b":  p.TopicB,
							"sessions": p.Sessions,
						}); lerr != nil {
							fmt.Fprintf(os.Stderr, "[flint] read trail candidate: %v\n", lerr)
						}
					}
				}
			}
		}
	}
	out, mErr := json.Marshal(struct {
		Status  string          `json:"status"`
		Min     int             `json:"min"`
		Count   int             `json:"count"`
		Pairs   []readTrailPair `json:"pairs,omitempty"`
		Summary string          `json:"summary"`
	}{Status: "read-trails", Min: clusterMin, Count: len(pairs), Pairs: pairs,
		Summary: fmt.Sprintf("탐색 이정표 쌍 %d건", len(pairs))})
	if mErr != nil {
		fmt.Fprintln(stdout, wire.ErrLine(mErr))
		return 1
	}
	fmt.Fprintln(stdout, string(out))
	return 0
}
