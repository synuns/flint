package hero

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/synuns/flint/lib/dashboard"
	"github.com/synuns/flint/lib/knowledge"
)

type HeroStatCard struct {
	Key       string
	Value     string
	Unit      string
	Def       string
	Spark     string
	SparkFill string
	Delta     string
	DeltaTone string
	Note      string
	Alert     bool
}

type HeroBanner struct {
	Title string
	Sub   string
	Link  string
}

type HeroData struct {
	Headline string
	Banner   HeroBanner
	Stats    []HeroStatCard
}

func newHeroData(rep dashboard.ReportOutput, days int, tabs dashboard.TabsData) HeroData {
	return HeroData{
		Headline: knowledge.HotHeadline("", rep.Counts.Active, rep.Counts.Pending, 0, nil),
		Banner:   newHeroBanner(rep),
		Stats:    newHeroStats(rep, days, tabs),
	}
}

func newHeroBanner(rep dashboard.ReportOutput) HeroBanner {
	if len(rep.Diagnosis) == 0 {
		return HeroBanner{}
	}
	parts := make([]string, 0, len(rep.Diagnosis))
	for _, d := range rep.Diagnosis {
		parts = append(parts, fmt.Sprintf("%s (%s)", d.Value, d.Signal))
	}
	return HeroBanner{
		Title: fmt.Sprintf("건강 신호 %d건 — 확인 필요", len(rep.Diagnosis)),
		Sub:   strings.Join(parts, " · ") + " — 각 신호의 권고 조치는 행 클릭",
		Link:  fmt.Sprintf("%d건 처리하기 →", len(rep.Diagnosis)),
	}
}

func newHeroStats(rep dashboard.ReportOutput, days int, tabs dashboard.TabsData) []HeroStatCard {
	sig := make(map[string]bool, len(rep.Diagnosis))
	for _, d := range rep.Diagnosis {
		sig[d.Signal] = true
	}
	maxAge, expiringSoon := 0, 0
	for _, it := range tabs.Pending.Items {
		if it.AgeDays > maxAge {
			maxAge = it.AgeDays
		}
		if it.ExpiringSoon {
			expiringSoon++
		}
	}
	sparkVals := make([]int, 0, len(rep.Days))
	for _, d := range rep.Days {
		sparkVals = append(sparkVals, d.Read)
	}
	spark, sparkFill := sparkPaths(sparkVals)
	savings := "—"
	if rep.Effect.Cost.SavingsLowerBoundBytes > 0 {
		savings = fmt.Sprintf("절약 ≈ %.1fKB", float64(rep.Effect.Cost.SavingsLowerBoundBytes)/1024)
	}
	return []HeroStatCard{
		{Key: "hero.stat.active", Value: strconv.Itoa(rep.Counts.Active), Unit: "건", Def: "Active knowledge",
			Note: fmt.Sprintf("90일 미접근 %d건 · 무독 %d건", rep.Stale.Days90, rep.Stale.NeverRead), Alert: sig["dead_knowledge"]},
		{Key: "hero.stat.hit_pct", Value: strconv.Itoa(rep.Effect.HitPct), Unit: fmt.Sprintf("%% · %d일", days), Def: "Recall hit rate",
			Spark: spark, SparkFill: sparkFill, Note: fmt.Sprintf("빈 검색 %d%%", rep.ZeroPct), Alert: sig["recall_led_below_goal"]},
		{Key: "hero.stat.dup_prevented", Value: strconv.Itoa(rep.Effect.DupPrevented), Unit: fmt.Sprintf("회 · %d일", days), Def: "Duplicates prevented",
			Note: savings},
		{Key: "hero.stat.pending", Value: strconv.Itoa(rep.Counts.Pending), Unit: "건", Def: "Pending approvals",
			Delta: fmt.Sprintf("최고령 +%dd", maxAge), DeltaTone: "warn", Note: fmt.Sprintf("만료 임박 %d건", expiringSoon), Alert: sig["pending_backlog"]},
	}
}

func sparkPaths(vals []int) (line, area string) {
	if len(vals) < 2 {
		return "", ""
	}
	const w, h = 20.0, 36.0
	min, max := vals[0], vals[0]
	for _, v := range vals {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	if max == min {
		max++
	}
	var b strings.Builder
	for i, v := range vals {
		x := w * float64(i) / float64(len(vals)-1)
		y := h - 2 - float64(v-min)/float64(max-min)*(h-4)
		if i == 0 {
			fmt.Fprintf(&b, "M%.1f %.1f", x, y)
		} else {
			fmt.Fprintf(&b, " L%.1f %.1f", x, y)
		}
	}
	line = b.String()
	area = line + fmt.Sprintf(" L%.1f %.1f L0 %.1f Z", w, h, h)
	return line, area
}
