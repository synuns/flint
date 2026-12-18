package cli

import (
	"context"
	"io"

	"github.com/synuns/flint/lib/knowledge"
)

func init() {
	Register("pending", runPendingEntry)
}

func runPendingEntry(ctx context.Context, st Store, args []string, stdin io.Reader, stdout io.Writer) int {
	return knowledge.RunPending(ctx, st, args, stdin, stdout)
}
