package cli

import (
	"context"

	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

func init() {
	knowledge.ConflictCountFn = func(ctx context.Context, st wire.Store) int {
		cs, ok := st.(ConflictStore)
		if !ok {
			return 0
		}
		n, err := ops.CountConflictPairs(ctx, cs, suspectsDefaultLimit)
		if err != nil {
			return 0
		}
		return n
	}
}
