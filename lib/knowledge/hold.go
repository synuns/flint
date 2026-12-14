package knowledge

import (
	"context"
	"fmt"

	"github.com/synuns/flint/lib/wire"
)

type holdStore interface {
	HoldPending(ctx context.Context, id int) error
}

func HoldPending(ctx context.Context, st wire.Store, id int) error {
	hs, ok := st.(holdStore)
	if !ok {
		return fmt.Errorf("hold: injected store does not implement HoldPending")
	}
	return hs.HoldPending(ctx, id)
}
