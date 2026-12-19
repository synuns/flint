package cli

import (
	"context"

	"github.com/synuns/flint/lib/db"
)

var _ interface {
	GapQueryClusters(ctx context.Context, minGroup int) ([]db.GapCluster, error)
} = (*realStore)(nil)

var _ interface {
	ReadTrailPairs(ctx context.Context, minSessions int) ([]db.ReadTrail, error)
} = (*realStore)(nil)

var _ interface {
	CurationClusters(ctx context.Context, minCount, minBad int) ([]db.CurationCluster, error)
	ClusterSubgroups(ctx context.Context, source, claim string, minBad, minGroup int) ([]db.Subgroup, error)
} = (*realStore)(nil)
