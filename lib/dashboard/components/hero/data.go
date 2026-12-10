package hero

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/synuns/flint/lib/dashboard"
	"github.com/synuns/flint/lib/knowledge"
)

type HeroStatCard struct {
	Key          string
	Value        string
	Def          string
	HelpKey      string
	Help         string
	Spark        string
	SparkFill    string
	DeltaTone    string
	Alert        bool
	Days         int
	Days90       int
	NeverRead    int
	ZeroPct      int
	Savings      string
	MaxAge       int
	ExpiringSoon int
}

type HeroBanner struct {
	N        int
	SubParts string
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
		N:        len(rep.Diagnosis),
		SubParts: strings.Join(parts, " · "),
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
	savings := ""
	if rep.Effect.Cost.SavingsLowerBoundBytes > 0 {
		savings = fmt.Sprintf("%.1fKB", float64(rep.Effect.Cost.SavingsLowerBoundBytes)/1024)
	}
	return []HeroStatCard{
		{Key: "hero.stat.active", Value: strconv.Itoa(rep.Counts.Active), Def: "Active knowledge",
			HelpKey: "hero.help.active", Help: "활성 지식 수 — status가 active인 지식 행, 무효화·pending·만료 제외. 90일 미접근·무독은 보조 지표로 별도 집계",
			Days90: rep.Stale.Days90, NeverRead: rep.Stale.NeverRead, Alert: sig["dead_knowledge"]},
		{Key: "hero.stat.hit_pct", Value: strconv.Itoa(rep.Effect.HitPct), Def: "Recall hit rate",
			HelpKey: "hero.help.hit_pct", Help: "검색 적중률 = (회상 reads − 빈 검색) ÷ 전체 회상 reads · 리포트 기간 일별 합산 기준",
			Days: days, Spark: spark, SparkFill: sparkFill, ZeroPct: rep.ZeroPct, Alert: sig["recall_led_below_goal"]},
		{Key: "hero.stat.dup_prevented", Value: strconv.Itoa(rep.Effect.DupPrevented), Def: "Duplicates prevented",
			HelpKey: "hero.help.dup_prevented", Help: "리포트 기간 동안 content_hash가 기존 지식과 같아 저장을 건너뛴 중복 쓰기 수 — 절약 하한은 차단 건수 × 요약 평균 바이트",
			Days: days, Savings: savings},
		{Key: "hero.stat.pending", Value: strconv.Itoa(rep.Counts.Pending), Def: "Pending approvals",
			HelpKey: "hero.help.pending", Help: "status가 pending인 승인 대기 지식 수 — 승급·병합·만료 판정 대기. 최고령 대기 일수와 만료 임박 건수 표기",
			DeltaTone: "warn", MaxAge: maxAge, ExpiringSoon: expiringSoon, Alert: sig["pending_backlog"]},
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
