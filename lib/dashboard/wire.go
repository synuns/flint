package dashboard

import (
	"context"

	"github.com/synuns/flint/lib/dashboard/components/graph"
	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

type Store = wire.Store

type ReportOutput = ops.ReportOutput

type ReportDay = ops.ReportDay

type DiagnosisItem = ops.DiagnosisItem

type EffectOutput = ops.EffectOutput

type EngineInfo = db.EngineInfo

type TabsData = ops.TabsData

type HeatBandData = ops.HeatBandData

type ReportCollector func(ctx context.Context, st Store, days int) (ReportOutput, error)

var (
	collectReport  ReportCollector = ops.CollectReport
	buildTabsData                  = ops.BuildTabsData
	buildHeatBand                  = ops.BuildHeatBand
	serveGraphPage                 = graph.ServePage
	serveGraphJSON                 = graph.ServeJSON
	opsServeSlots                  = ops.RegisteredServeSlots
)
