package loopband

import (
	"github.com/synuns/flint/lib/ops"
)

type loopStage struct {
	Metric    string
	Dot       string
	Name      string
	NameKey   string
	Sub       string
	SubKey    string
	Calls     int
	Detail    string
	DetailKey string
	Out       *loopTransition
}

type loopTransition struct {
	Metric    string
	Label     string
	RateKey   string
	Pct       int
	NA        bool
	Detail    string
	DetailKey string
}

type loopBandData struct {
	Days         int
	SessionsN    int
	HasData      bool
	MeteringWarn bool
	Stages       []loopStage
	ReinjectPct  int
	ReinjectNA   bool
}

func newLoopBandData(rep ops.ReportOutput, days int) loopBandData {
	sumHot := 0
	sumWrite := 0
	for _, d := range rep.Days {
		sumHot += d.Hot
		sumWrite += d.Write
	}
	reads := rep.Effect.ReadEventsN
	approve := rep.Curation.ApproveDone
	reinjectN := sumHot * rep.Effect.RecallLedPct / 100

	stages := []loopStage{
		{Metric: "hot_injections", Dot: "chart-blue", Name: "주입", NameKey: "loop.stage.inject", Sub: "핫 헤드라인", SubKey: "loop.stage.inject.sub", Calls: sumHot, Detail: "세션 시작 시 주입된 핫 헤드라인 수(리포트 창 hot 합계)", DetailKey: "loop.stage.inject.detail"},
		{Metric: "read_events_n", Dot: "chart-green", Name: "회상", NameKey: "loop.stage.recall", Sub: "검색·조회", SubKey: "loop.stage.recall.sub", Calls: reads, Detail: "저장된 지식을 검색·조회한 read 이벤트 수", DetailKey: "loop.stage.recall.detail"},
		{Metric: "writes_n", Dot: "chart-amber", Name: "확장", NameKey: "loop.stage.expand", Sub: "새 지식 저장", SubKey: "loop.stage.expand.sub", Calls: sumWrite, Detail: "창 내 새로 저장한 쓰기 수(리포트 창 write 합계)", DetailKey: "loop.stage.expand.detail"},
		{Metric: "approve_done", Dot: "chart-gray", Name: "증류·승인", NameKey: "loop.stage.distill", Sub: "큐레이션 확정", SubKey: "loop.stage.distill.sub", Calls: approve, Detail: "pending 승인 완료 수(approve_done)", DetailKey: "loop.stage.distill.detail"},
		{Metric: "reinject_est", Dot: "accent", Name: "재주입", NameKey: "loop.stage.reinject", Sub: "다음 세션 시작 주입", SubKey: "loop.stage.reinject.sub", Calls: reinjectN, Detail: "주입 수에 회상 선행 비율(recall_led_pct)을 적용한 추정치", DetailKey: "loop.stage.reinject.detail"},
	}

	transitions := []loopTransition{
		{Metric: "hot_read_chain_pct", Label: "주입→회상", RateKey: "loop.rate.hot_read_chain_pct", Pct: rep.Effect.HotReadChainPct, NA: sumHot == 0, Detail: "주입된 핫 헤드라인이 회상으로 이어진 비율(hot_read_chain_pct)", DetailKey: "loop.trans.hotread.detail"},
		{Metric: "pair_pct", Label: "회상→쓰기", RateKey: "loop.rate.pair_pct", Pct: rep.Effect.PairPct, NA: reads == 0, Detail: "회상 후 30분 내 쓰기로 이어진 비율(pair_pct)", DetailKey: "loop.trans.pair.detail"},
		{Metric: "approve_write_pct", Label: "승인", RateKey: "loop.rate.approve", Pct: ops.PctOf(approve, sumWrite), NA: sumWrite == 0, Detail: "쓰기 대비 승인 완료 비율(approve_done / write 합성)", DetailKey: "loop.trans.approve.detail"},
		{Metric: "recall_led_pct", Label: "회상 선행", RateKey: "loop.rate.recall_led_pct", Pct: rep.Effect.RecallLedPct, NA: reads == 0, Detail: "회상이 쓰기에 앞선 세션 비율(recall_led_pct)", DetailKey: "loop.trans.recall.detail"},
	}
	for i := range stages {
		if i < len(transitions) {
			stages[i].Out = &transitions[i]
		}
	}

	meteringWarn := false
	for _, d := range rep.Diagnosis {
		if d.Signal == "metering_silent" {
			meteringWarn = true
			break
		}
	}

	return loopBandData{
		Days:         days,
		SessionsN:    reads,
		HasData:      sumHot > 0 || reads > 0 || sumWrite > 0,
		MeteringWarn: meteringWarn,
		Stages:       stages,
		ReinjectPct:  rep.Effect.RecallLedPct,
		ReinjectNA:   reads == 0,
	}
}

func init() {
	ops.RegisterServeSlot(loopBandTmpl)
}
