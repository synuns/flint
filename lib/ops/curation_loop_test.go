package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/internal/testengine"
	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
)

type curationLoopStore struct {
	*reportSlowStore
}

func (s *curationLoopStore) CurationClusters(ctx context.Context, minCount, minBad int) ([]db.CurationCluster, error) {
	return s.repo.CurationClusters(ctx, minCount, minBad)
}

func (s *curationLoopStore) Approve(ctx context.Context, id int, claim string) error {
	return s.repo.Approve(ctx, id, claim)
}

func (s *curationLoopStore) Counts(ctx context.Context) (db.Counts, error) {
	return s.repo.Counts(ctx)
}

func (s *curationLoopStore) DupGroups(ctx context.Context, limit int) ([]db.DupGroup, error) {
	return s.repo.DupGroups(ctx, limit)
}

func (s *curationLoopStore) Invalidate(ctx context.Context, ids []int, reason string) (int64, error) {
	return s.repo.Invalidate(ctx, ids, reason)
}

func (s *curationLoopStore) Supersede(ctx context.Context, oldID, newID int, at time.Time) (int64, error) {
	return s.repo.Supersede(ctx, oldID, newID, at)
}

func (s *curationLoopStore) PruneInvalidated(ctx context.Context, before time.Time) (int64, error) {
	return s.repo.PruneInvalidated(ctx, before)
}

func (s *curationLoopStore) PruneRecallEvents(ctx context.Context, before time.Time) (int64, error) {
	return s.repo.PruneRecallEvents(ctx, before)
}

func (s *curationLoopStore) Merge(ctx context.Context, fromID, toID int) error {
	return s.repo.Merge(ctx, fromID, toID)
}

type curationLoopAuditJSON struct {
	Status  string `json:"status"`
	MinBad  int    `json:"min_bad"`
	Count   int    `json:"count"`
	Items   []struct {
		ID        int    `json:"id"`
		Topic     string `json:"topic"`
		BadRecall int    `json:"bad_recall"`
		Recommend string `json:"recommend"`
	} `json:"items"`
	Summary string `json:"summary"`
	Clusters *[]struct {
		Source string `json:"source"`
		Claim  string `json:"claim"`
		Count  int    `json:"count"`
	} `json:"clusters"`
}

func TestCurationLoopEndToEnd(t *testing.T) {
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
	st := &curationLoopStore{reportSlowStore: &reportSlowStore{repo: repo, pool: pool}}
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
	recs := make([]map[string]any, 0, 12)
	for i := 0; i < 4; i++ {
		topic := fmt.Sprintf("demo cur loop %d %d", i, uniq)
		recs = append(recs,
			map[string]any{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무용 행",
				"tags": ":hook:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-cur-t-%d-%d", i, uniq),
				"status":       "active", "claim": "event",
			},
			map[string]any{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
				"tags": ":demo:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-cur-s1-%d-%d", i, uniq),
				"status":       "active", "claim": "event", "invalid_at": time.Now(),
			},
			map[string]any{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
				"tags": ":demo:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-cur-s2-%d-%d", i, uniq),
				"status":       "active", "claim": "event", "invalid_at": time.Now(),
			})
	}
	ids, err := st.InsertBatch(ctx, recs)
	if err != nil {
		t.Fatalf("시딩: %v", err)
	}
	for i := 0; i < 4; i++ {
		if err := repo.BumpRecallScores(ctx, ids[i*3+1:i*3+3]); err != nil {
			t.Fatalf("형제 회상 시딩: %v", err)
		}
	}

	runAudit := func() curationLoopAuditJSON {
		t.Helper()
		var out strings.Builder
		if code := RunMaintain(ctx, st, []string{"--recall-audit"}, nil, &out); code != 0 {
			t.Fatalf("recall-audit exit = %d: %s", code, out.String())
		}
		var got curationLoopAuditJSON
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &got); err != nil {
			t.Fatalf("JSON 파싱: %v — %s", err, out.String())
		}
		return got
	}

	first := runAudit()
	if first.Status != "recall-audit" || first.MinBad != 2 {
		t.Fatalf("기존 권고 스키마 변동: status=%q min_bad=%d", first.Status, first.MinBad)
	}
	if len(first.Items) != 4 {
		t.Fatalf("items = %d행, want 4(무용 행 각 bad_recall 2 ≥ min_bad 2): %+v", len(first.Items), first.Items)
	}
	for _, it := range first.Items {
		if it.Recommend != "expire" {
			t.Fatalf("권고 = %q, want expire(자기 회상 0): %+v", it.Recommend, it)
		}
	}
	if first.Summary == "" {
		t.Fatal("summary 부재 — 기존 필드 후방호환 위반")
	}
	if first.Clusters == nil || len(*first.Clusters) != 1 {
		t.Fatalf("clusters = %v, want 1건: %+v", first.Clusters, first.Clusters)
	}
	c := (*first.Clusters)[0]
	if c.Source != "hook" || c.Claim != "event" || c.Count != 4 {
		t.Fatalf("clusters[0] = %+v, want hook×event Count 4(fresh DB 폴백 임계 3 충족)", c)
	}

	candRows, err := st.Query(ctx,
		`SELECT id, status, claim, payload->>'proposal', payload->>'count', (payload->'evidence')->>0
		 FROM knowledge WHERE topic = $1`, "캡처 정책: hook event")
	if err != nil {
		t.Fatalf("후보 조회: %v", err)
	}
	if len(candRows) != 1 {
		t.Fatalf("메타 후보 = %d행, want 1(pending 적립): %+v", len(candRows), candRows)
	}
	candID, _ := strconv.Atoi(fmt.Sprint(candRows[0][0]))
	candStatus, _ := candRows[0][1].(string)
	candClaim, _ := candRows[0][2].(string)
	proposal, _ := candRows[0][3].(string)
	candCount, _ := candRows[0][4].(string)
	evidenceFirst, _ := candRows[0][5].(string)
	if candStatus != "pending" || candClaim != "decision" {
		t.Fatalf("후보 상태 = %q claim=%q, want pending/decision", candStatus, candClaim)
	}
	if proposal == "" || !strings.Contains(proposal, "hook") || !strings.Contains(proposal, "event") {
		t.Fatalf("후보 proposal = %q, want source·claim 포함 제안 문장", proposal)
	}
	if candCount != "4" {
		t.Fatalf("후보 payload.count = %q, want 4", candCount)
	}
	if want := strconv.Itoa(ids[0]); evidenceFirst != want {
		t.Fatalf("후보 evidence[0] = %q, want 시드 무용 행 첫 id %q", evidenceFirst, want)
	}

	second := runAudit()
	again, err := st.Query(ctx, `SELECT count(*) FROM knowledge WHERE topic = $1`, "캡처 정책: hook event")
	if err != nil || len(again) == 0 {
		t.Fatalf("재적립 조회: %v", err)
	}
	nRe, _ := strconv.Atoi(strings.TrimSpace(fmt.Sprint(again[0][0])))
	if nRe != 1 {
		t.Fatalf("재실행 후 후보 = %d행, want 1(lookupHash 멱등)", nRe)
	}
	if second.Clusters == nil || len(*second.Clusters) != 1 {
		t.Fatalf("재실행 clusters = %v, want 1건", second.Clusters)
	}

	var approveOut strings.Builder
	if code := knowledge.RunApprove(ctx, st, []string{"--id", strconv.Itoa(candID)}, nil, &approveOut); code != 0 {
		t.Fatalf("approve exit = %d: %s", code, approveOut.String())
	}
	approved, err := st.Query(ctx,
		`SELECT status, claim, payload->>'proposal' FROM knowledge WHERE id = $1`, candID)
	if err != nil || len(approved) != 1 {
		t.Fatalf("승격 행 조회: %v", err)
	}
	gotStatus, _ := approved[0][0].(string)
	gotClaim, _ := approved[0][1].(string)
	gotProposal, _ := approved[0][2].(string)
	if gotStatus != "active" {
		t.Fatalf("승격 후 status = %q, want active", gotStatus)
	}
	if gotClaim != "decision" {
		t.Fatalf("승격 후 claim = %q, want decision", gotClaim)
	}
	if gotProposal == "" {
		t.Fatalf("승격 후 payload.proposal 부재")
	}
}
