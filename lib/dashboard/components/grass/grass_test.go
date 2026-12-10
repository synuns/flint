package grass

import (
	"context"
	"encoding/json"
	"html"
	"html/template"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

type grassFakeStore struct {
	wire.HistoryStubs
	recallAt []time.Time
	writeAt  []time.Time
	readAt   []time.Time
	now      time.Time
}

func (f *grassFakeStore) Migrate(ctx context.Context) error { return nil }
func (f *grassFakeStore) InsertBatch(ctx context.Context, recs []map[string]any) ([]int, error) {
	return nil, nil
}
func (f *grassFakeStore) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return false, nil
}
func (f *grassFakeStore) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (f *grassFakeStore) Commit(ctx context.Context, msg string) (string, error) {
	return "abc123", nil
}
func (f *grassFakeStore) Ping(ctx context.Context) error { return nil }
func (f *grassFakeStore) Close()                         {}
func (f *grassFakeStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	return nil, nil
}

func (f *grassFakeStore) DailyRecallCounts(ctx context.Context, kind string, days int) ([]wire.DayCount, error) {
	now := f.now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var cutoff time.Time
	if days > 0 {
		cutoff = now.AddDate(0, 0, -days)
	}
	buckets := map[string]int{}
	add := func(ts time.Time) {
		ts = ts.UTC()
		if !cutoff.IsZero() && ts.Before(cutoff) {
			return
		}
		buckets[ts.Format("2006-01-02")]++
	}
	switch kind {
	case "recall":
		for _, ts := range f.recallAt {
			add(ts)
		}
	case "write":
		for _, ts := range f.writeAt {
			add(ts)
		}
	case "pair":
		for _, r := range f.readAt {
			r = r.UTC()
			if !cutoff.IsZero() && r.Before(cutoff) {
				continue
			}
			for _, w := range f.writeAt {
				w = w.UTC()
				if !w.Before(r) && !w.After(r.Add(30*time.Minute)) {
					buckets[r.Format("2006-01-02")]++
					break
				}
			}
		}
	default:
		return nil, nil
	}
	out := make([]wire.DayCount, 0, len(buckets))
	for d, n := range buckets {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			continue
		}
		out = append(out, wire.DayCount{Day: t.UTC(), Count: n})
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1].Day.After(out[j].Day); j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out, nil
}

func grassTestNow() time.Time {
	return time.Date(2026, 11, 30, 15, 4, 5, 0, time.UTC)
}

func TestGrassDefineRegistered(t *testing.T) {
	for _, src := range ops.RegisteredServeSlots() {
		if strings.Contains(src, `{{define "heat_band"}}`) {
			return
		}
	}
	t.Fatal("heat_band define이 ops serve 슬롯에 자가 등록되지 않음")
}

func TestGrassQuantileBins(t *testing.T) {
	nonzero := []int{1, 2, 3, 4, 100}
	th := grassQuantiles(nonzero)
	if th != [3]int{2, 3, 4} {
		t.Fatalf("grassQuantiles(%v) = %v, want [2 3 4]", nonzero, th)
	}
	cases := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 2},
		{4, 3},
		{100, 4},
	}
	for _, c := range cases {
		if got := grassLevel(c.count, th); got != c.want {
			t.Errorf("grassLevel(%d) = %d, want %d", c.count, got, c.want)
		}
	}
	ties := grassQuantiles([]int{7, 7, 7})
	for _, c := range []int{7, 7, 7} {
		if got := grassLevel(c, ties); got != 1 {
			t.Errorf("동일값 분포 level = %d, want 1(최저 단계로 결정적 폴딩)", got)
		}
	}
}

func TestGrassGrid53WeeksUTC(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	f := &grassFakeStore{now: grassTestNow()}
	data := newGrassCardData(context.Background(), f)
	if len(data.Cells) != 53*7 {
		t.Fatalf("셀 수 = %d, want 371(53주 × 7일)", len(data.Cells))
	}
	first, last := data.Cells[0], data.Cells[len(data.Cells)-1]
	if first.Date != "2025-12-01" || first.X != 0 || first.Y != 24 {
		t.Fatalf("첫 셀 = %+v, want 2025-12-01 월요일 (0,24)(내보낸 Grid Area 좌표)", first)
	}
	if last.X != 52*14 || last.Y != 24+6*14 {
		t.Fatalf("마지막 셀 좌표 = (%d,%d), want (%d,%d)(내보낸 값 — 셀 11+피치 14)", last.X, last.Y, 52*14, 24+6*14)
	}
	if last.Date != "2026-12-06" {
		t.Fatalf("마지막 셀 = %s, want 2026-12-06(이번 주 일요일 — 이번 주 열 부분 채움)", last.Date)
	}
	todaySeen := false
	for _, c := range data.Cells {
		if c.Date == "2026-11-30" {
			todaySeen = true
		}
		if c.Date > "2026-11-30" && c.Count != 0 {
			t.Fatalf("미래 셀 %s에 데이터 %d건", c.Date, c.Count)
		}
	}
	if !todaySeen {
		t.Fatalf("오늘(2026-11-30) 셀 없음")
	}
	for i, c := range data.Cells {
		want := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i)
		if got, err := time.Parse("2006-01-02", c.Date); err != nil || !got.Equal(want) {
			t.Fatalf("셀 %d 날짜 = %s, want %s(연속 일자)", i, c.Date, want.Format("2006-01-02"))
		}
		wantX, wantY := (i/7)*14, 24+(i%7)*14
		if c.X != wantX || c.Y != wantY {
			t.Fatalf("셀 %d 좌표 = (%d,%d), want (%d,%d)(주 열·요일 행)", i, c.X, c.Y, wantX, wantY)
		}
	}
}

func TestGrassRecallWindowAndUTCBoundary(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	now := grassTestNow()
	f := &grassFakeStore{
		now: now,
		recallAt: []time.Time{
			now.AddDate(0, 0, -30),
			time.Date(2026, 11, 29, 23, 59, 59, 0, time.UTC),
			time.Date(2026, 11, 30, 0, 0, 1, 0, time.UTC),
			now.AddDate(0, 0, -100),
		},
	}
	data := newGrassCardData(context.Background(), f)
	var payload struct {
		Recall struct {
			Window int            `json:"window"`
			Total  int            `json:"total"`
			Days   map[string]any `json:"days"`
		} `json:"recall"`
	}
	if err := json.Unmarshal([]byte(data.JSON), &payload); err != nil {
		t.Fatalf("JSON 페이로드 파싱: %v", err)
	}
	if payload.Recall.Window != 90 {
		t.Fatalf("회상 창 = %d, want 90", payload.Recall.Window)
	}
	if payload.Recall.Total != 3 {
		t.Fatalf("회상 총합 = %d, want 3(100일 전 이벤트 제외)", payload.Recall.Total)
	}
	if _, ok := payload.Recall.Days["2026-11-29"]; !ok {
		t.Fatalf("UTC 23:59:59 이벤트가 11-29 버킷에 없음: %v", payload.Recall.Days)
	}
	if _, ok := payload.Recall.Days["2026-11-30"]; !ok {
		t.Fatalf("UTC 00:00:01 이벤트가 11-30 버킷에 없음: %v", payload.Recall.Days)
	}
	old := now.AddDate(0, 0, -100).UTC().Format("2006-01-02")
	if _, ok := payload.Recall.Days[old]; ok {
		t.Fatalf("90일 창 밖 이벤트(%s)가 포함됨", old)
	}
	for _, c := range data.Cells {
		if c.Date == old && (c.Count != 0 || c.Level != 0) {
			t.Fatalf("90일 밖 셀 = (%d, %d), want (0, 0)(보존 범위 밖 빈 셀)", c.Count, c.Level)
		}
	}
}

func TestGrassWriteFullPeriodPair14d(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	now := grassTestNow()
	old := now.AddDate(0, 0, -200)
	f := &grassFakeStore{
		now:      now,
		writeAt:  []time.Time{old, now.AddDate(0, 0, -5).Add(10 * time.Minute), now.AddDate(0, 0, -3).Add(2 * time.Hour)},
		readAt:   []time.Time{now.AddDate(0, 0, -5), now.AddDate(0, 0, -3), now.AddDate(0, 0, -20)},
		recallAt: nil,
	}
	data := newGrassCardData(context.Background(), f)
	var payload struct {
		Write struct {
			Window int            `json:"window"`
			Total  int            `json:"total"`
			Days   map[string]any `json:"days"`
		} `json:"write"`
		Pair struct {
			Window int            `json:"window"`
			Total  int            `json:"total"`
			Days   map[string]any `json:"days"`
		} `json:"pair"`
	}
	if err := json.Unmarshal([]byte(data.JSON), &payload); err != nil {
		t.Fatalf("JSON 페이로드 파싱: %v", err)
	}
	if payload.Write.Window != 0 {
		t.Fatalf("쓰기 창 = %d, want 0(전체 기간)", payload.Write.Window)
	}
	if payload.Write.Total != 3 {
		t.Fatalf("쓰기 총합 = %d, want 3(200일 전 포함 전체)", payload.Write.Total)
	}
	if _, ok := payload.Write.Days[old.UTC().Format("2006-01-02")]; !ok {
		t.Fatalf("200일 전 쓰기가 전체 기간에서 누락: %v", payload.Write.Days)
	}
	if payload.Pair.Window != 14 {
		t.Fatalf("결합 창 = %d, want 14", payload.Pair.Window)
	}
	if payload.Pair.Total != 1 {
		t.Fatalf("결합 총합 = %d, want 1(30분 내 쓰기 1건만 — 2시간 후 무효·14일 밖 제외)", payload.Pair.Total)
	}
	paired := now.AddDate(0, 0, -5).UTC().Format("2006-01-02")
	if _, ok := payload.Pair.Days[paired]; !ok {
		t.Fatalf("결합일 %s 누락: %v", paired, payload.Pair.Days)
	}
}

func TestGrassEmptyStore(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	f := &grassFakeStore{now: grassTestNow()}
	data := newGrassCardData(context.Background(), f)
	if !data.Empty {
		t.Fatalf("빈 저장소 Empty = false, want true")
	}
	if data.Total != 0 {
		t.Fatalf("빈 저장소 Total = %d, want 0", data.Total)
	}
	for _, c := range data.Cells {
		if c.Level != 0 || c.Count != 0 {
			t.Fatalf("빈 저장소 셀 (%s) = (%d, %d), want (0, 0)", c.Date, c.Count, c.Level)
		}
	}
	var payload map[string]struct {
		Total int            `json:"total"`
		Days  map[string]any `json:"days"`
	}
	if err := json.Unmarshal([]byte(data.JSON), &payload); err != nil {
		t.Fatalf("빈 저장소 JSON 파싱: %v", err)
	}
	if len(payload) != 3 {
		t.Fatalf("지표 수 = %d, want 3", len(payload))
	}
	for k, m := range payload {
		if m.Total != 0 || len(m.Days) != 0 {
			t.Fatalf("빈 저장소 지표 %s = (%d, %d일), want (0, 0일)", k, m.Total, len(m.Days))
		}
	}
}

type grassPageData struct {
	Heat *GrassCardData
}

func renderGrassCard(t *testing.T, data *GrassCardData) string {
	t.Helper()
	tmpl := template.New("serve_page")
	parsed, err := tmpl.Parse(grassCardTmpl)
	if err != nil {
		t.Fatalf("Parse grassCardTmpl: %v", err)
	}
	page := grassPageData{Heat: data}
	var buf strings.Builder
	if err := parsed.ExecuteTemplate(&buf, "heat_band", page); err != nil {
		t.Fatalf("ExecuteTemplate heat_band: %v", err)
	}
	return buf.String()
}

func TestGrassTemplateRender(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	f := &grassFakeStore{
		now:      grassTestNow(),
		recallAt: []time.Time{grassTestNow().AddDate(0, 0, -1), grassTestNow().AddDate(0, 0, -1), grassTestNow()},
	}
	data := newGrassCardData(context.Background(), f)
	tmpl := template.Must(template.New("grass_test").Parse(grassCardTmpl))
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, "heat_band", grassPageData{Heat: data}); err != nil {
		t.Fatalf("heat_band 렌더: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		`data-heat-band`,
		`data-i18n="grass.title"`,
		`data-heat-metric="recall"`,
		`data-heat-metric="write"`,
		`data-heat-metric="pair"`,
		`aria-pressed="true"`,
		`role="img"`,
		`data-i18n="grass.legend.less"`,
		`data-i18n="grass.legend.more"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("렌더 결과에 %s 없음", want)
		}
	}
	if got := strings.Count(out, `data-date=`); got != 371 {
		t.Errorf("셀 rect 수 = %d, want 371", got)
	}
	if !strings.Contains(out, `width="11" height="11" rx="3"`) {
		t.Errorf("셀 크기/라운드(11px·rx3) 미적용")
	}
	if !strings.Contains(out, `viewBox="0 0 739 125"`) {
		t.Errorf("그리드 viewBox(739x125 — 내보낸 Grid Area 739x95+월 라벨 마진) 불일치")
	}
	if strings.Contains(out, `data-i18n="grass.wd.`) {
		t.Errorf("좌측 요일 라벨(grass.wd.*)이 렌더 결과에 잔류")
	}
	if !strings.Contains(out, "2026-11-29") || !strings.Contains(out, `aria-label="2026-11-29 · 2"`) {
		t.Errorf("셀 aria-label(일자·건수) 접근성 라벨 없음")
	}
	i := strings.Index(out, `data-metrics="`)
	if i < 0 {
		t.Fatalf("data-metrics JSON 속성 없음")
	}
	rest := out[i+len(`data-metrics="`):]
	attr := html.UnescapeString(rest[:strings.Index(rest, `"`)])
	var payload map[string]any
	if err := json.Unmarshal([]byte(attr), &payload); err != nil {
		t.Fatalf("data-metrics JSON 디코딩: %v", err)
	}
	if _, ok := payload["recall"]; !ok {
		t.Errorf("data-metrics에 recall 키 없음")
	}
}

func TestGrassHeadMetaComposition(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	data := newGrassCardData(context.Background(), &grassFakeStore{
		now:      grassTestNow(),
		recallAt: []time.Time{grassTestNow().AddDate(0, 0, -1)},
	})
	out := renderGrassCard(t, data)
	if !strings.Contains(out, `class="heat-help"`) || !strings.Contains(out, `class="heat-help-q"`) {
		t.Fatal("헤드 도움말 배지(14x14 r7·? 표기) 없음")
	}
	if !strings.Contains(out, `data-i18n-title="grass.help"`) {
		t.Fatal("잔디 도움말 i18n 키 없음")
	}
	if !strings.Contains(out, `농도 1~4는 활동 있는 날의 사분위수 기준, UTC 집계"`) {
		t.Fatal("잔디 도움말 계산식 해설 없음")
	}
	if rw := strings.Count(out, `class="heat-win"`); rw != 3 {
		t.Fatalf("세그먼트 기간 서브라벨(2행 구조) = %d, want 3(회상·쓰기·결합)", rw)
	}
	if strings.Contains(out, `data-heat-period`) {
		t.Fatal("세그먼트 밖 기간 라벨 잔재 — 내보낸 구조는 기간이 세그 2행 내부")
	}
}

func TestGrassTooltipFidelity(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	data := newGrassCardData(context.Background(), &grassFakeStore{
		now:      grassTestNow(),
		recallAt: []time.Time{grassTestNow().AddDate(0, 0, -1), grassTestNow()},
	})
	out := renderGrassCard(t, data)
	if !strings.Contains(out, `class="tooltip heat-tip"`) || !strings.Contains(out, "data-heat-tip") {
		t.Fatal("툴팁 요소(tooltip+heat-tip 조합) 없음 — 셀 호버 툴팁은 JS 포함 필수")
	}
	if !strings.Contains(out, `data-heat-tip-main`) || !strings.Contains(out, `data-heat-tip-sub`) {
		t.Fatal("툴팁 2행(일자·건수 메인 + 지표·원천 서브) 없음")
	}
	for _, tok := range []string{"var(--grass-l0)", "var(--grass-l1)", "var(--grass-l2)", "var(--grass-l3)", "var(--grass-l4)", "var(--tooltip-bg)", "var(--tooltip-ink)", "var(--tooltip-sub)"} {
		if !strings.Contains(out, tok) {
			t.Errorf("내보낸 팔레트 토큰 %s 없음 — 5단계 빈·툴팁 색 불일치", tok)
		}
	}
	if !strings.Contains(out, "recall_events") || !strings.Contains(out, "knowledge") || !strings.Contains(out, "read_events") {
		t.Error("툴팁 서브 라인 원천 테이블명(recall_events·knowledge·read_events) 없음")
	}
	if !strings.Contains(out, "document.addEventListener('mouseover'") || !strings.Contains(out, "document.addEventListener('mouseout'") {
		t.Fatal("툴팁 호버 처리가 문서 위임이 아님 — main 교체 후 리스너 유실")
	}
	if strings.Contains(out, "addEventListener('mouseenter')") {
		t.Fatal("mouseenter 직접 바인딩 — 위임으로 구현해야 함")
	}
}

func TestGrassFootTotalAndGuide(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	data := newGrassCardData(context.Background(), &grassFakeStore{
		now:      grassTestNow(),
		recallAt: []time.Time{grassTestNow().AddDate(0, 0, -1), grassTestNow(), grassTestNow()},
	})
	out := renderGrassCard(t, data)
	if !strings.Contains(out, `data-heat-total`) || !strings.Contains(out, ">3</strong>") {
		t.Fatal("풋 합계(라벨+모노 수치) 없음")
	}
	if !strings.Contains(out, `data-heat-foot-range`) || !strings.Contains(out, `data-heat-foot-name`) {
		t.Fatal("풋 Total 문구의 활성 지표·기간 스팬 없음(최근 90일 총 회상 N회 조합)")
	}
	if !strings.Contains(out, `class="heat-utc"`) {
		t.Fatal("풋 UTC 칩(bg #232824·UTC 기준) 없음")
	}
	if !strings.Contains(out, "width:12px") || !strings.Contains(out, "border-radius:3px") {
		t.Error("범례 스와치 12x12·r3 미적용")
	}
	for i := 0; i <= 4; i++ {
		if !strings.Contains(out, "heat-sw heat-l"+string(rune('0'+i))) {
			t.Fatalf("범례 스와치 heat-l%d 없음", i)
		}
	}
}

func TestGrassEmptyRender(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	data := newGrassCardData(context.Background(), &grassFakeStore{now: grassTestNow()})
	tmpl := template.Must(template.New("grass_test_empty").Parse(grassCardTmpl))
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, "heat_band", grassPageData{Heat: data}); err != nil {
		t.Fatalf("빈 저장소 heat_band 렌더: %v", err)
	}
	out := b.String()
	if !strings.Contains(out, "전 구간 0") {
		t.Errorf("빈 저장소 상태 문구(전 구간 0) 없음")
	}
	if !strings.Contains(out, `data-i18n="grass.empty.body"`) {
		t.Errorf("빈 저장소 문구 i18n 키 없음")
	}
}

func TestGrassTemplateI18nKeysAndDelegation(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	data := newGrassCardData(context.Background(), &grassFakeStore{
		now:      grassTestNow(),
		recallAt: []time.Time{grassTestNow().AddDate(0, 0, -1)},
	})
	out := renderGrassCard(t, data)
	if !strings.Contains(out, `data-i18n="grass.month.`) {
		t.Fatal("월 라벨에 i18n 키 부재 — en 전환 시 월 라벨이 한글로 잔류")
	}
	if !strings.Contains(out, `data-i18n-aria-label="grass.aria"`) || !strings.Contains(out, `data-i18n-aria-label="grass.metric_group"`) {
		t.Fatal("잔디 SVG·컨트롤 aria-label 미키화")
	}
	if !strings.Contains(out, "document.addEventListener('click'") {
		t.Fatal("잔디 클릭 처리가 문서 위임이 아님 — 폴링 갱신(main 교체) 후 지표 전환·셀 선택 리스너 유실")
	}
	if strings.Contains(out, "c.addEventListener(") || strings.Contains(out, "b.addEventListener('click', function () { apply(") {
		t.Fatal("밴드 요소에 직접 리스너 부착 잔재 — main 교체 시 소실")
	}
}

func TestGrassGridFillsBandEdge(t *testing.T) {
	saved := grassNowFn
	grassNowFn = grassTestNow
	t.Cleanup(func() { grassNowFn = saved })
	data := newGrassCardData(context.Background(), &grassFakeStore{now: grassTestNow()})
	out := renderGrassCard(t, data)
	if !strings.Contains(out, `<rect class="heat-c heat-l0" data-date="2025-12-01" x="0" y="24" width="11"`) {
		t.Fatal("첫 셀이 x=0에서 시작하지 않음 — 밴드 좌측 오프셋 잔여")
	}
	if !strings.Contains(out, `<text x="0" y="12"`) {
		t.Fatal("첫 월 라벨이 x=0에서 시작하지 않음 — 라벨 폭 오프셋 잔여")
	}
	if !strings.Contains(out, `.heat-grid{width:100%;height:auto;display:block}`) {
		t.Fatal("SVG 폭 100%·블록 정합 CSS 없음 — 밴드 폭 미충전")
	}
	if want := `viewBox="0 0 ` + strconv.Itoa(52*14+11) + ` 125"`; !strings.Contains(out, want) {
		t.Fatalf("viewBox 폭이 셀 총폭(52*14+11=739)과 불일치: want %s", want)
	}
}

func TestGrassStoreStubDefault(t *testing.T) {
	st := &grassStubOnlyStore{}
	got, err := st.DailyRecallCounts(context.Background(), "recall", 90)
	if err != nil || got != nil {
		t.Fatalf("HistoryStubs 기본 동작 = (%v, %v), want (nil, nil)(우아한 열등)", got, err)
	}
	data := newGrassCardData(context.Background(), st)
	if !data.Empty {
		t.Fatalf("스텁 저장소에서 Empty = false, want true")
	}
}

type grassStubOnlyStore struct {
	wire.HistoryStubs
}

func (s *grassStubOnlyStore) Migrate(ctx context.Context) error { return nil }
func (s *grassStubOnlyStore) InsertBatch(ctx context.Context, recs []map[string]any) ([]int, error) {
	return nil, nil
}
func (s *grassStubOnlyStore) ExistsHash(ctx context.Context, hash string) (bool, error) {
	return false, nil
}
func (s *grassStubOnlyStore) ExistsProject(ctx context.Context, name string) (bool, error) {
	return false, nil
}
func (s *grassStubOnlyStore) Commit(ctx context.Context, msg string) (string, error) {
	return "abc123", nil
}
func (s *grassStubOnlyStore) Ping(ctx context.Context) error { return nil }
func (s *grassStubOnlyStore) Close()                         {}
func (s *grassStubOnlyStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	return nil, nil
}

func TestGrassFakeMatchesRealRepo(t *testing.T) {
	if os.Getenv("SUPERLITE_REAL") != "1" {
		t.Skip("SUPERLITE_REAL=1일 때만 실 store 검증")
	}
	ctx := context.Background()
	r, err := db.NewRepo(ctx, testengine.Scratch(t))
	if err != nil {
		t.Skipf("real store unavailable: %v", err)
	}
	defer r.Close()
	if err := r.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	now := time.Now().UTC()
	dayA := now.AddDate(0, 0, -2)
	dayB := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 1, 0, time.UTC)
	ids, err := r.InsertBatch(ctx, []map[string]any{
		{"kind": "knowledge", "topic": "토픽-t5-grass-a", "summary": "요약",
			"tags": ":a:", "confidence": 0.9, "content_hash": "t5-grass-a-" + now.Format("150405.000000000")},
		{"kind": "knowledge", "topic": "토픽-t5-grass-b", "summary": "요약",
			"tags": ":a:", "confidence": 0.9, "content_hash": "t5-grass-b-" + now.Format("150405.000000001")},
	})
	if err != nil || len(ids) < 2 {
		t.Fatalf("InsertBatch: ids=%v err=%v", ids, err)
	}
	events := []time.Time{
		time.Date(dayA.Year(), dayA.Month(), dayA.Day(), 23, 59, 59, 0, time.UTC),
		dayB,
	}
	if err := r.ReplayRecallEvents(ctx, []db.RecallReplay{
		{ID: ids[0], Score: 1, LastRecalled: events[0]},
		{ID: ids[1], Score: 1, LastRecalled: events[1]},
	}); err != nil {
		t.Fatalf("ReplayRecallEvents: %v", err)
	}
	real, err := r.DailyRecallCounts(ctx, "recall", 90)
	if err != nil {
		t.Fatalf("실 store DailyRecallCounts: %v", err)
	}
	fake := &grassFakeStore{now: now, recallAt: events}
	want, err := fake.DailyRecallCounts(ctx, "recall", 90)
	if err != nil {
		t.Fatalf("fake DailyRecallCounts: %v", err)
	}
	if len(real) != len(want) {
		t.Fatalf("일 버킷 수 실=%d fake=%d(UTC 일 경계 동일해야)", len(real), len(want))
	}
	for i := range real {
		if !real[i].Day.Equal(want[i].Day) || real[i].Count != want[i].Count {
			t.Fatalf("버킷 %d 실=(%v %d) fake=(%v %d)", i, real[i].Day, real[i].Count, want[i].Day, want[i].Count)
		}
	}
}
