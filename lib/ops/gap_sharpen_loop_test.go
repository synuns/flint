package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
)

type gapSharpenLoopStore struct {
	*curationLoopStore
}

func (s *gapSharpenLoopStore) GapQueryClusters(ctx context.Context, minGroup int) ([]db.GapCluster, error) {
	return s.repo.GapQueryClusters(ctx, minGroup)
}

func (s *gapSharpenLoopStore) DupRowByHash(ctx context.Context, hash string) (knowledge.DupMeta, bool, error) {
	id, topic, state, exists, err := s.repo.DupRowByHash(ctx, hash)
	return knowledge.DupMeta{ID: id, Topic: topic, State: state}, exists, err
}

type gapLoopAuditJSON struct {
	Status   string `json:"status"`
	Min      int    `json:"min"`
	Count    int    `json:"count"`
	Clusters *[]struct {
		Anchor  string   `json:"anchor"`
		Queries []string `json:"queries"`
		Count   int      `json:"count"`
	} `json:"clusters"`
	Summary string `json:"summary"`
}

func TestGapSharpenLoopEndToEnd(t *testing.T) {
	ctx := context.Background()
	scratchDSN := testengine.Scratch(t)
	repo, err := db.NewRepo(ctx, scratchDSN)
	if err != nil {
		t.Fatalf("NewRepo: %v", err)
	}
	pool, err := db.Connect(ctx, scratchDSN)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	st := &gapSharpenLoopStore{curationLoopStore: &curationLoopStore{reportSlowStore: &reportSlowStore{repo: repo, pool: pool}}}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	for _, g := range db.SchemaGates() {
		if err := g.Ensure(ctx, repo); err != nil {
			t.Fatalf("schema gate v%d: %v", g.Version, err)
		}
	}

	uniq := time.Now().UnixNano()
	seedQueries := func(queries ...string) {
		t.Helper()
		recs := make([]map[string]any, 0, len(queries))
		for i, q := range queries {
			recs = append(recs, map[string]any{
				"kind": "knowledge", "topic": "격차 후보: " + q, "summary": "합성 데모 회상 실패 질의",
				"tags": ":gap-candidate:", "confidence": 0.5,
				"content_hash": fmt.Sprintf("demo-gaploop-%d-%d", i, uniq),
				"status":       "pending", "claim": "event",
			})
		}
		uniq++
		if _, ierr := st.InsertBatch(ctx, recs); ierr != nil {
			t.Fatalf("시딩: %v", ierr)
		}
	}

	runAudit := func() gapLoopAuditJSON {
		t.Helper()
		var out strings.Builder
		if code := RunMaintain(ctx, st, []string{"--gap-audit"}, nil, &out); code != 0 {
			t.Fatalf("gap-audit exit = %d: %s", code, out.String())
		}
		var got gapLoopAuditJSON
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &got); err != nil {
			t.Fatalf("JSON 파싱: %v — %s", err, out.String())
		}
		return got
	}

	categoryRows := func() [][]any {
		t.Helper()
		rows, qerr := st.Query(ctx,
			`SELECT id, status, claim, payload->'axes'->>'kind', payload->'axes'->>'anchor',
			        payload->>'count', (payload->'evidence')->>0
			 FROM knowledge WHERE topic LIKE '회상 격차: %'`)
		if qerr != nil {
			t.Fatalf("메타 후보 조회: %v", qerr)
		}
		return rows
	}

	seedQueries(
		"릴리스 게이트 확인", "릴리스 서명 확인", "릴리스 태그 확인",
		"폴백 재현 확인", "도큐 링크 확인", "환경 포트 확인")

	first := runAudit()
	if first.Status != "gap-audit" || first.Min != 3 {
		t.Fatalf("응답 스키마 변동: status=%q min=%d", first.Status, first.Min)
	}
	if first.Count != 1 || first.Clusters == nil || len(*first.Clusters) != 1 {
		t.Fatalf("clusters = %d건, want 1: %+v", first.Count, first.Clusters)
	}
	c := (*first.Clusters)[0]
	if c.Anchor != "릴리스" || c.Count != 3 || len(c.Queries) != 3 {
		t.Fatalf("clusters[0] = %+v, want 릴리스 3행", c)
	}
	if want := "릴리스 게이트 확인"; c.Queries[0] != want {
		t.Fatalf("queries[0] = %q, want %q", c.Queries[0], want)
	}
	if first.Summary == "" {
		t.Fatal("summary 부재")
	}

	cand := categoryRows()
	if len(cand) != 1 {
		t.Fatalf("회상 격차 메타 후보 = %d행, want 1: %+v", len(cand), cand)
	}
	gotStatus, _ := cand[0][1].(string)
	gotClaim, _ := cand[0][2].(string)
	gotKind, _ := cand[0][3].(string)
	gotAnchor, _ := cand[0][4].(string)
	gotCount, _ := cand[0][5].(string)
	evidenceFirst, _ := cand[0][6].(string)
	if gotStatus != "pending" || gotClaim != "decision" {
		t.Fatalf("후보 status=%q claim=%q, want pending/decision", gotStatus, gotClaim)
	}
	if gotKind != "recall-gap" || gotAnchor != "릴리스" {
		t.Fatalf("후보 axes = (%q, %q), want (recall-gap, 릴리스)", gotKind, gotAnchor)
	}
	if gotCount != "3" {
		t.Fatalf("후보 payload.count = %q, want 3", gotCount)
	}
	if evidenceFirst == "" {
		t.Fatal("후보 evidence 부재")
	}

	runAudit()
	if rows := categoryRows(); len(rows) != 1 {
		t.Fatalf("재실행 메타 후보 = %d행, want 1(멱등)", len(rows))
	}

	seedQueries("브루 포뮬러 확인", "플러그 경로 확인")

	third := runAudit()
	if third.Count != 1 || third.Clusters == nil || len(*third.Clusters) != 1 {
		t.Fatalf("파편 추가 후 clusters = %d건, want 1: %+v", third.Count, third.Clusters)
	}
	afterRows := categoryRows()
	if len(afterRows) != 1 {
		t.Fatalf("파편 추가 후 메타 후보 = %d행, want 1(신규 후보 없음)", len(afterRows))
	}
	if afterRows[0][1] != cand[0][1] || fmt.Sprint(afterRows[0][0]) != fmt.Sprint(cand[0][0]) {
		t.Fatalf("기존 후보 불변 위반: %+v vs %+v", afterRows[0], cand[0])
	}
	if third.Min != 3 || third.Status != "gap-audit" {
		t.Fatalf("재실행 응답 스키마 변동: %+v", third)
	}

	if code := RunMaintain(ctx, st, []string{"--wat"}, nil, &strings.Builder{}); code != 3 {
		t.Fatalf("기존 maintain usage 회귀: exit = %d, want 3", code)
	}
}
