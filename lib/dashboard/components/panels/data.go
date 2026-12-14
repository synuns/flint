package panels

import (
	"errors"
	"math"
	"strconv"

	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/ops"
)

const pendingPreviewLimit = 6

const chartHeight = 75

type Charts struct {
	Dates      []string `json:"dates"`
	Reads      []int    `json:"reads"`
	Zeros      []int    `json:"zeros"`
	ReadBytes  []int    `json:"read_bytes"`
	HotBytes   []int    `json:"hot_bytes"`
	BriefBytes []int    `json:"brief_bytes"`
}

func BuildChartsData(rep ops.ReportOutput) Charts {
	c := Charts{
		Dates:      make([]string, 0, len(rep.Days)),
		Reads:      make([]int, 0, len(rep.Days)),
		Zeros:      make([]int, 0, len(rep.Days)),
		ReadBytes:  make([]int, 0, len(rep.Days)),
		HotBytes:   make([]int, 0, len(rep.Days)),
		BriefBytes: make([]int, 0, len(rep.Days)),
	}
	for _, d := range rep.Days {
		c.Dates = append(c.Dates, d.Date)
		c.Reads = append(c.Reads, d.Read)
		c.Zeros = append(c.Zeros, d.ReadZero)
		c.ReadBytes = append(c.ReadBytes, d.ReadBytes)
		c.HotBytes = append(c.HotBytes, d.HotBytes)
		c.BriefBytes = append(c.BriefBytes, d.BriefBytes)
	}
	return c
}

type Data struct {
	Days   int
	Report ops.ReportOutput
	Tabs   ops.TabsData
}

type Specs struct {
	ExactPct        string
	Top1Pct         string
	MRR             string
	NearPct         string
	FallbackPct     string
	ChainPct        string
	HotReadChainPct string
	ReadEventsN     string
	Savings         string
	InjectionCost   string
}

type Bar struct {
	Read, Hot, Brief int
	Date             string
	ReadS            string
	HotS             string
	BriefS           string
}

type DayTip struct {
	Date string
	X    string
	W    string
	Hit  int
	Zero int
}

type Lines struct{ Hit, Zero string }

type Cause struct {
	Total      int
	OwnedPct   string
	UnownedPct string
	OwnedN     int
	UnownedN   int
}

type Budget struct{ Cur, Max, Pct int }

type Budgets struct{ Hot, Brief Budget }

type P95 struct {
	Read    string
	Brief   string
	ReadOK  bool
	BriefOK bool
}

func humanBytes(n int) string {
	switch {
	case n < 1024:
		return strconv.Itoa(n) + "B"
	case n < 1024*1024:
		kb := float64(n) / 1024
		if kb == math.Trunc(kb) {
			return strconv.Itoa(int(kb)) + "KB"
		}
		return strconv.FormatFloat(kb, 'f', 1, 64) + "KB"
	default:
		mb := float64(n) / 1024 / 1024
		if mb == math.Trunc(mb) {
			return strconv.Itoa(int(mb)) + "MB"
		}
		return strconv.FormatFloat(mb, 'f', 1, 64) + "MB"
	}
}

func pctStr(f float64) string {
	return strconv.FormatFloat(f, 'f', 1, 64) + "%"
}

func shortDate(s string) string {
	if len(s) >= 6 {
		return s[5:]
	}
	return s
}

var errBudget = errors.New("panels: budget override needs page-build store access")

func budgetKV(string, string) (string, error) { return "", errBudget }

func (d Data) PanelSpecs() Specs {
	e := d.Report.Effect
	return Specs{
		ExactPct:        strconv.Itoa(e.ExactPct) + "%",
		Top1Pct:         strconv.Itoa(e.Top1Pct) + "%",
		MRR:             strconv.FormatFloat(e.MRR, 'f', 3, 64),
		NearPct:         strconv.Itoa(e.NearPct) + "%",
		FallbackPct:     strconv.Itoa(e.FallbackPct) + "%",
		ChainPct:        strconv.Itoa(e.ChainPct) + "%",
		HotReadChainPct: strconv.Itoa(e.HotReadChainPct) + "%",
		ReadEventsN:     strconv.Itoa(e.ReadEventsN),
		Savings:         humanBytes(e.Cost.SavingsLowerBoundBytes),
		InjectionCost:   humanBytes(e.Cost.HitInjectionCostBytes),
	}
}

func (d Data) PanelAxis() []string {
	days := d.Report.Days
	if len(days) == 0 {
		return nil
	}
	mid := days[len(days)/2]
	return []string{
		shortDate(days[0].Date),
		shortDate(mid.Date),
		shortDate(days[len(days)-1].Date),
	}
}

func linePath(vals []int) string {
	if len(vals) < 2 {
		return ""
	}
	maxV := 1
	for _, v := range vals {
		if v > maxV {
			maxV = v
		}
	}
	path := ""
	step := 400.0 / float64(len(vals)-1)
	for i, v := range vals {
		x := 10.0 + float64(i)*step
		y := 100.0 - float64(v)/float64(maxV)*85.0
		if i == 0 {
			path = "M" + strconv.FormatFloat(x, 'f', 1, 64) + " " + strconv.FormatFloat(y, 'f', 1, 64)
		} else {
			path += " L" + strconv.FormatFloat(x, 'f', 1, 64) + " " + strconv.FormatFloat(y, 'f', 1, 64)
		}
	}
	return path
}

func (d Data) PanelLines() Lines {
	var hit, zero []int
	for _, day := range d.Report.Days {
		hit = append(hit, day.Read-day.ReadZero)
		zero = append(zero, day.ReadZero)
	}
	return Lines{Hit: linePath(hit), Zero: linePath(zero)}
}

func (d Data) PanelBars() []Bar {
	if len(d.Report.Days) == 0 {
		return nil
	}
	maxTotal := 0
	for _, day := range d.Report.Days {
		total := day.ReadBytes + day.HotBytes + day.BriefBytes
		if total > maxTotal {
			maxTotal = total
		}
	}
	if maxTotal == 0 {
		return nil
	}
	bars := make([]Bar, 0, len(d.Report.Days))
	for _, day := range d.Report.Days {
		bars = append(bars, Bar{
			Read:   day.ReadBytes * chartHeight / maxTotal,
			Hot:    day.HotBytes * chartHeight / maxTotal,
			Brief:  day.BriefBytes * chartHeight / maxTotal,
			Date:   day.Date,
			ReadS:  humanBytes(day.ReadBytes),
			HotS:   humanBytes(day.HotBytes),
			BriefS: humanBytes(day.BriefBytes),
		})
	}
	return bars
}

func (d Data) PanelLineDays() []DayTip {
	days := d.Report.Days
	if len(days) == 0 {
		return nil
	}
	tips := make([]DayTip, 0, len(days))
	w := 420.0 / float64(len(days))
	for i, day := range days {
		tips = append(tips, DayTip{
			Date: day.Date,
			X:    strconv.FormatFloat(float64(i)*w, 'f', 1, 64),
			W:    strconv.FormatFloat(w, 'f', 1, 64),
			Hit:  day.Read - day.ReadZero,
			Zero: day.ReadZero,
		})
	}
	return tips
}

func (d Data) PanelCause() Cause {
	unowned := d.Report.Effect.ZeroHitUnownedPct
	owned := 100 - unowned
	total := 0
	for _, day := range d.Report.Days {
		total += day.ReadZero
	}
	ownedN := int(float64(total) * owned / 100)
	return Cause{
		Total:      total,
		OwnedPct:   pctStr(owned),
		UnownedPct: pctStr(unowned),
		OwnedN:     ownedN,
		UnownedN:   total - ownedN,
	}
}

func (d Data) PanelBudgets() Budgets {
	curHot, curBrief := 0, 0
	for _, day := range d.Report.Days {
		curHot += day.Hot
		curBrief += day.Brief
	}
	hotMax := knowledge.HotBudget(budgetKV)
	briefMax := knowledge.BriefBudget(budgetKV)
	pct := func(cur, max int) int {
		if max <= 0 {
			return 0
		}
		if cur >= max {
			return 100
		}
		return cur * 100 / max
	}
	return Budgets{
		Hot:   Budget{Cur: curHot, Max: hotMax, Pct: pct(curHot, hotMax)},
		Brief: Budget{Cur: curBrief, Max: briefMax, Pct: pct(curBrief, briefMax)},
	}
}

func (d Data) PanelP95() P95 {
	e := d.Report.Effect
	readOK := e.Cost.Read.P95Bytes > 0
	briefOK := e.Cost.Brief.P95Bytes > 0
	read := "조회 —"
	if readOK {
		read = humanBytes(e.Cost.Read.P95Bytes)
	}
	brief := "프로젝트 요약 —"
	if briefOK {
		brief = humanBytes(e.Cost.Brief.P95Bytes)
	}
	return P95{Read: read, Brief: brief, ReadOK: readOK, BriefOK: briefOK}
}

func (d Data) PendingPreviewLimit() int {
	return pendingPreviewLimit
}

func (d Data) PendingMore() int {
	n := len(d.Tabs.Pending.Items) - pendingPreviewLimit
	if n < 0 {
		return 0
	}
	return n
}
