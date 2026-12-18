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

type gapClusterStore interface {
	GapQueryClusters(ctx context.Context, minGroup int) ([]db.GapCluster, error)
}

var landGapCategoryCandidate = knowledge.LandGapCategoryCandidate

type gapAuditCluster struct {
	Anchor  string   `json:"anchor"`
	Queries []string `json:"queries"`
	Count   int      `json:"count"`
}

func maintainRunGapAudit(ctx context.Context, r *maintainRequest, stdout io.Writer) int {
	clusterMin := store.DefaultThresholds().CurationClusterMin
	if th, err := wire.LoadThresholds(ctx, r.ms); err == nil && th.CurationClusterMin != 0 {
		clusterMin = th.CurationClusterMin
	}
	var clusters []gapAuditCluster
	if clusterMin > 0 {
		if gs, ok := r.ms.(gapClusterStore); ok {
			gc, gerr := gs.GapQueryClusters(ctx, clusterMin)
			if gerr != nil {
				fmt.Fprintf(os.Stderr, "[flint] gap clusters: %v\n", gerr)
			} else {
				clusters = make([]gapAuditCluster, 0, len(gc))
				for _, c := range gc {
					queries := c.Queries
					if len(queries) > knowledge.GapCategoryQueriesCap {
						queries = queries[:knowledge.GapCategoryQueriesCap]
					}
					clusters = append(clusters, gapAuditCluster{Anchor: c.Anchor, Queries: queries, Count: c.Count})
					if c.Count >= clusterMin {
						if _, lerr := landGapCategoryCandidate(ctx, r.ms, map[string]any{
							"anchor":   c.Anchor,
							"queries":  c.Queries,
							"count":    c.Count,
							"evidence": c.Evidence,
						}); lerr != nil {
							fmt.Fprintf(os.Stderr, "[flint] gap category candidate: %v\n", lerr)
						}
					}
				}
			}
		}
	}
	out, mErr := json.Marshal(struct {
		Status   string            `json:"status"`
		Min      int               `json:"min"`
		Count    int               `json:"count"`
		Clusters []gapAuditCluster `json:"clusters,omitempty"`
		Summary  string            `json:"summary"`
	}{Status: "gap-audit", Min: clusterMin, Count: len(clusters), Clusters: clusters,
		Summary: fmt.Sprintf("회상 격차 클러스터 %d건", len(clusters))})
	if mErr != nil {
		fmt.Fprintln(stdout, wire.ErrLine(mErr))
		return 1
	}
	fmt.Fprintln(stdout, string(out))
	return 0
}
