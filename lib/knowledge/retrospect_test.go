package knowledge

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
)

func retrospectFixture(ref, topic, summary string) SourcedItem {
	return SourcedItem{
		Source:  "incident",
		Ref:     ref,
		Kind:    "rule-block",
		Topic:   topic,
		Summary: summary,
		Claim:   "lesson",
	}
}

func retrospectLongSummary(seed string) string {
	return strings.Repeat("합성 데모 회고 요약 "+seed+" ", 6)
}

func TestLandRetrospectDedup(t *testing.T) {
	ctx := context.Background()
	long := retrospectLongSummary("a")
	short := "짧은 요약"
	items := []SourcedItem{
		retrospectFixture("incident:L1", "인코딩 회귀 테스트 추가", long),
		retrospectFixture("incident:L1", "인코딩 회귀 테스트 추가", long),
		{Source: "git", Ref: "git:abc1234", Kind: "fix", Topic: "마스킹 회귀 방어", Summary: retrospectLongSummary("b"), Claim: "lesson"},
		{Source: "git", Ref: "git:def5678", Kind: "adr", Topic: "롤백 경로 결정", Summary: retrospectLongSummary("c"), Claim: "decision"},
		retrospectFixture("incident:L9", "미완성 짧은 행", short),
	}
	f := &fakeStore{}
	got, err := LandRetrospect(ctx, f, items, 50, 40, true)
	if err != nil {
		t.Fatalf("LandRetrospect: %v", err)
	}
	want := RetrospectReport{Added: 3, Skipped: 1, Rejected: 1}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if len(f.inserted) != 3 {
		t.Fatalf("inserted %d행, want 3행", len(f.inserted))
	}

	t.Run("test_existing_hash_skips", func(t *testing.T) {
		f := &fakeStore{exists: true}
		got, err := LandRetrospect(ctx, f, items[:1], 50, 40, true)
		if err != nil {
			t.Fatalf("LandRetrospect: %v", err)
		}
		if got.Skipped != 1 || got.Added != 0 {
			t.Fatalf("got %+v, want Skipped 1·Added 0", got)
		}
		if len(f.inserted) != 0 {
			t.Fatalf("inserted %d행, want 0행", len(f.inserted))
		}
	})
}

func TestLandRetrospectEvidenceGate(t *testing.T) {
	ctx := context.Background()
	f := &fakeStore{}
	items := []SourcedItem{
		retrospectFixture("incident:L3", "배포 금지 규칙", "never 배포는 게이트 통과 후에만 수행한다 "+strings.Repeat("규칙 준수 ", 8)),
	}
	got, err := LandRetrospect(ctx, f, items, 50, 10, true)
	if err != nil {
		t.Fatalf("LandRetrospect: %v", err)
	}
	if got.Added != 1 {
		t.Fatalf("rule-type 행이 게이트 통과 실패: %+v", got)
	}
	if len(f.inserted) != 1 {
		t.Fatalf("inserted %d행, want 1행", len(f.inserted))
	}
	if origin, _ := f.inserted[0]["origin"].(string); origin != "retrospect:incident:incident:L3" {
		t.Fatalf("origin = %q, want retrospect:incident:incident:L3", origin)
	}

	bare := map[string]any{
		"kind": "knowledge", "topic": "게이트 위반 행",
		"summary": "never 근거 없는 규칙 행은 거부된다 " + strings.Repeat("위반 ", 8),
		"tags":    []string{"process"},
	}
	if missing := retrospectGateMissing(bare); len(missing) == 0 {
		t.Fatalf("근거 미첨부 rule-type 행이 게이트 통과: %+v", bare)
	}
	if missing := retrospectGateMissing(f.inserted[0]); len(missing) != 0 {
		t.Fatalf("근거 첨부 행 게이트 오탐: %v", missing)
	}
}

func TestLandRetrospectBudgetStops(t *testing.T) {
	ctx := context.Background()
	items := []SourcedItem{
		retrospectFixture("incident:L1", "예산 항목 1", retrospectLongSummary("a")),
		retrospectFixture("incident:L2", "예산 항목 2", retrospectLongSummary("b")),
		retrospectFixture("incident:L3", "예산 항목 3", retrospectLongSummary("c")),
		retrospectFixture("incident:L4", "예산 항목 4", retrospectLongSummary("d")),
	}
	f := &fakeStore{}
	got, err := LandRetrospect(ctx, f, items, 2, 40, true)
	if err != nil {
		t.Fatalf("LandRetrospect: %v", err)
	}
	want := RetrospectReport{Added: 2}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if len(f.inserted) != 2 {
		t.Fatalf("inserted %d행, want 2행(예산 도달 중단)", len(f.inserted))
	}
}

func TestLandRetrospectSanitizes(t *testing.T) {
	ctx := context.Background()
	fixtureHome := "/Us" + "ers/sample"
	items := []SourcedItem{
		retrospectFixture("incident:L3 demo@example.com", "연락처 user@example.com 기록",
			"경로 "+fixtureHome+"/notes.md 와 메일 bob@example.net 가 포함된 "+strings.Repeat("합성 요약 ", 8)),
	}
	f := &fakeStore{}
	got, err := LandRetrospect(ctx, f, items, 50, 10, true)
	if err != nil {
		t.Fatalf("LandRetrospect: %v", err)
	}
	if got.Added != 1 {
		t.Fatalf("got %+v, want Added 1", got)
	}
	rec := f.inserted[0]
	topic, _ := rec["topic"].(string)
	if strings.Contains(topic, "user@example.com") || !strings.Contains(topic, "[email]") {
		t.Fatalf("topic 미살균: %q", topic)
	}
	summary, _ := rec["summary"].(string)
	if strings.Contains(summary, fixtureHome) || !strings.Contains(summary, "[home]") {
		t.Fatalf("summary 홈경로 미살균: %q", summary)
	}
	if strings.Contains(summary, "bob@example.net") || !strings.Contains(summary, "[email]") {
		t.Fatalf("summary 이메일 미살균: %q", summary)
	}
	origin, _ := rec["origin"].(string)
	if strings.Contains(origin, "demo@example.com") || !strings.Contains(origin, "[email]") {
		t.Fatalf("origin 미살균: %q", origin)
	}
}

func TestLandRetrospectNoCommitNoWrite(t *testing.T) {
	ctx := context.Background()
	items := []SourcedItem{
		retrospectFixture("incident:L1", "드라이런 항목 1", retrospectLongSummary("a")),
		retrospectFixture("incident:L2", "드라이런 항목 2", retrospectLongSummary("b")),
	}
	f := &fakeStore{}
	got, err := LandRetrospect(ctx, f, items, 50, 40, false)
	if err != nil {
		t.Fatalf("LandRetrospect: %v", err)
	}
	if got.Added != 2 {
		t.Fatalf("dry-run would-be Added = %d, want 2", got.Added)
	}
	if len(f.inserted) != 0 {
		t.Fatalf("commit=false인데 %d행 기록됨", len(f.inserted))
	}
}

func TestLandRetrospectRealSlow(t *testing.T) {
	if _, ok := seamRealDSN(); !ok {
		t.Skip("SUPERLITE_REAL=1 required")
	}
	ctx := context.Background()
	scratchDSN := testengine.Scratch(t)
	repo, err := db.NewRepo(ctx, scratchDSN)
	if err != nil {
		t.Skipf("repo unavailable: %v", err)
	}
	t.Cleanup(repo.Close)
	if err := repo.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, g := range db.SchemaGates() {
		if err := g.Ensure(ctx, repo); err != nil {
			t.Fatalf("schema gate v%d: %v", g.Version, err)
		}
	}
	pool, err := db.Connect(ctx, scratchDSN)
	if err != nil {
		t.Skipf("pool unavailable: %v", err)
	}
	t.Cleanup(pool.Close)
	st := &writeRealStore{Repo: repo, pool: pool}

	uniq := fmt.Sprintf("demo retrospect land %d", time.Now().UnixNano())
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DELETE FROM knowledge WHERE topic = $1`, uniq); err != nil {
			t.Errorf("정리 실패: %v", err)
		}
	})
	items := []SourcedItem{
		retrospectFixture("incident:L1", uniq, retrospectLongSummary("r")),
	}
	got, err := LandRetrospect(ctx, st, items, 50, 40, true)
	if err != nil {
		t.Fatalf("LandRetrospect: %v", err)
	}
	if got.Added != 1 {
		t.Fatalf("got %+v, want Added 1", got)
	}
	rows, err := st.Query(ctx, `SELECT status, origin FROM knowledge WHERE topic = $1`, uniq)
	if err != nil {
		t.Fatalf("조회 실패: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("행 %d건, want 1건", len(rows))
	}
	if string(rows[0][0].(string)) != "pending" {
		t.Fatalf("status = %v, want pending", rows[0][0])
	}
	if o := rows[0][1].(string); !strings.HasPrefix(o, "retrospect:incident:") {
		t.Fatalf("origin = %q, want retrospect:incident: 접두", o)
	}
	got, err = LandRetrospect(ctx, st, items, 50, 40, true)
	if err != nil {
		t.Fatalf("LandRetrospect 2차: %v", err)
	}
	if got.Skipped != 1 || got.Added != 0 {
		t.Fatalf("재실행 중복 방지 실패: %+v", got)
	}
}
