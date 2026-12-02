package tabs

import (
	"context"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

type Data struct {
	Tabs        ops.TabsData
	Report      ops.ReportOutput
	Poll        int
	PollOn      bool
	GeneratedAt string
	Engine      db.EngineInfo
}

var BuildTabsData = func(ctx context.Context, st wire.Store, rep ops.ReportOutput) ops.TabsData {
	return ops.BuildTabsData(ctx, st, rep)
}
