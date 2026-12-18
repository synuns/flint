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

type sharpenLoopStore struct {
	*curationLoopStore
}

func (s *sharpenLoopStore) ClusterSubgroups(ctx context.Context, source, claim string, minBad, minGroup int) ([]db.Subgroup, error) {
	return s.repo.ClusterSubgroups(ctx, source, claim, minBad, minGroup)
}

func (s *sharpenLoopStore) UpdatePendingSummary(ctx context.Context, id int, summary string) (int64, error) {
	return s.repo.UpdatePendingSummary(ctx, id, summary)
}

func (s *sharpenLoopStore) DupRowByHash(ctx context.Context, hash string) (knowledge.DupMeta, bool, error) {
	id, topic, state, exists, err := s.repo.DupRowByHash(ctx, hash)
	return knowledge.DupMeta{ID: id, Topic: topic, State: state}, exists, err
}

func TestSharpenLoopEndToEnd(t *testing.T) {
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
	st := &sharpenLoopStore{curationLoopStore: &curationLoopStore{reportSlowStore: &reportSlowStore{repo: repo, pool: pool}}}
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
	seed := func(topic, key string) {
		t.Helper()
		recs := []map[string]any{
			{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무용 행",
				"tags": ":hook:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("sharpen-h-%s-%d", key, uniq),
				"status":       "active", "claim": "event",
			},
			{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
				"tags": ":demo:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("sharpen-s1-%s-%d", key, uniq),
				"status":       "active", "claim": "event", "invalid_at": time.Now(),
			},
			{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
				"tags": ":demo:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("sharpen-s2-%s-%d", key, uniq),
				"status":       "active", "claim": "event", "invalid_at": time.Now(),
			},
		}
		ids, ierr := st.InsertBatch(ctx, recs)
		if ierr != nil {
			t.Fatalf("시딩 %s: %v", key, ierr)
		}
		if err := repo.BumpRecallScores(ctx, ids[1:3]); err != nil {
			t.Fatalf("형제 회상 시딩 %s: %v", key, err)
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

	assertAuditSchema := func(got curationLoopAuditJSON, wantCount int) {
		t.Helper()
		if got.Status != "recall-audit" || got.MinBad != 2 {
			t.Fatalf("권고 스키마 변동: status=%q min_bad=%d", got.Status, got.MinBad)
		}
		if len(got.Items) != wantCount {
			t.Fatalf("items = %d행, want %d: %+v", len(got.Items), wantCount, got.Items)
		}
		if got.Summary == "" {
			t.Fatal("summary 부재 — 기존 필드 후방호환 위반")
		}
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("clusters = %v, want 1건: %+v", got.Clusters, got.Clusters)
		}
		c := (*got.Clusters)[0]
		if c.Source != "hook" || c.Claim != "event" || c.Count != wantCount {
			t.Fatalf("clusters[0] = %+v, want hook×event count %d", c, wantCount)
		}
	}

	l1Rows := func() [][]any {
		t.Helper()
		rows, qerr := st.Query(ctx,
			`SELECT id, status, summary FROM knowledge WHERE topic = $1`, "캡처 정책: hook event")
		if qerr != nil {
			t.Fatalf("L1 후보 조회: %v", qerr)
		}
		return rows
	}

	l2Count := func() int {
		t.Helper()
		rows, qerr := st.Query(ctx,
			`SELECT count(*) FROM knowledge WHERE topic LIKE '캡처 정책: hook event — %'`)
		if qerr != nil || len(rows) == 0 {
			t.Fatalf("L2 후보 조회: %v", qerr)
		}
		n, _ := strconv.Atoi(strings.TrimSpace(fmt.Sprint(rows[0][0])))
		return n
	}

	for _, n := range []string{"zero", "one", "two"} {
		seed("sharpen alpha demo "+n, "a-"+n)
	}

	first := runAudit()
	assertAuditSchema(first, 3)
	l1 := l1Rows()
	if len(l1) != 1 {
		t.Fatalf("L1 후보 = %d행, want 1: %+v", len(l1), l1)
	}
	l1ID, _ := strconv.Atoi(fmt.Sprint(l1[0][0]))
	if l2Count() != 0 {
		t.Fatalf("1차 실행 L2 파생 = %d건, want 0(단일 결집)", l2Count())
	}

	for _, n := range []string{"three", "four", "five"} {
		seed("sharpen alpha demo "+n, "b-"+n)
	}

	second := runAudit()
	assertAuditSchema(second, 6)
	l1 = l1Rows()
	if len(l1) != 1 || fmt.Sprint(l1[0][0]) != fmt.Sprint(l1ID) {
		t.Fatalf("재실행 L1 재적립 or id 변동: %+v", l1)
	}
	summary1, _ := l1[0][2].(string)
	if !strings.Contains(summary1, "무용 클러스터 6행") {
		t.Fatalf("L1 summary 갱신 부재(무용 6행): %q", summary1)
	}
	if l2Count() != 0 {
		t.Fatalf("2차 실행 L2 파생 = %d건, want 0(지배 단어 앵커 제외)", l2Count())
	}

	for _, n := range []string{"six", "seven", "eight"} {
		seed("sharpen beta gamma "+n, "c-"+n)
	}

	third := runAudit()
	assertAuditSchema(third, 9)
	l1 = l1Rows()
	summary1, _ = l1[0][2].(string)
	if !strings.Contains(summary1, "무용 클러스터 9행") {
		t.Fatalf("L1 summary 갱신 부재(무용 9행): %q", summary1)
	}
	l2Rows, qerr := st.Query(ctx,
		`SELECT topic, status, payload->>'subpattern', payload->>'parent_id', payload->>'count'
		 FROM knowledge WHERE topic LIKE '캡처 정책: hook event — %' ORDER BY topic`)
	if qerr != nil {
		t.Fatalf("L2 후보 조회: %v", qerr)
	}
	if len(l2Rows) != 2 {
		t.Fatalf("L2 파생 = %d건, want 2(앵커 beta·gamma — 회로 최소 파생 단위): %+v", len(l2Rows), l2Rows)
	}
	patterns := map[string]bool{}
	var betaID int
	for _, r := range l2Rows {
		topic, _ := r[0].(string)
		status, _ := r[1].(string)
		sub, _ := r[2].(string)
		parent, _ := r[3].(string)
		count, _ := r[4].(string)
		if status != "pending" || count != "3" {
			t.Fatalf("L2 %q status=%q count=%q, want pending/3", topic, status, count)
		}
		if parent != strconv.Itoa(l1ID) {
			t.Fatalf("L2 %q parent_id = %q, want L1 id %d", topic, parent, l1ID)
		}
		if sub == "" || !strings.Contains(topic, " — "+sub) {
			t.Fatalf("L2 topic %q subpattern %q 미포함", topic, sub)
		}
		if sub == "beta" {
			if rows2, err2 := st.Query(ctx,
				`SELECT id FROM knowledge WHERE topic = $1`, topic); err2 != nil || len(rows2) != 1 {
				t.Fatalf("beta L2 id 조회: %v", err2)
			} else {
				betaID, _ = strconv.Atoi(fmt.Sprint(rows2[0][0]))
			}
		}
		patterns[sub] = true
	}
	if !patterns["beta"] || !patterns["gamma"] {
		t.Fatalf("L2 subpattern = %v, want beta·gamma", patterns)
	}

	runAudit()
	if l2Count() != 2 {
		t.Fatalf("재실행 L2 재파생 = %d건, want 2(멱등)", l2Count())
	}
	if rows := l1Rows(); len(rows) != 1 {
		t.Fatalf("재실행 L1 재적립 = %d행, want 1(멱등)", len(rows))
	}

	var approveOut strings.Builder
	if code := knowledge.RunApprove(ctx, st, []string{"--id", strconv.Itoa(betaID)}, nil, &approveOut); code != 0 {
		t.Fatalf("approve exit = %d: %s", code, approveOut.String())
	}
	approved, qerr := st.Query(ctx,
		`SELECT status, claim, summary, payload->>'subpattern', payload->>'parent_id'
		 FROM knowledge WHERE id = $1`, betaID)
	if qerr != nil || len(approved) != 1 {
		t.Fatalf("승격 행 조회: %v", qerr)
	}
	gotStatus, _ := approved[0][0].(string)
	gotClaim, _ := approved[0][1].(string)
	gotSummary, _ := approved[0][2].(string)
	gotSub, _ := approved[0][3].(string)
	gotParent, _ := approved[0][4].(string)
	if gotStatus != "active" || gotClaim != "decision" {
		t.Fatalf("승격 후 status=%q claim=%q, want active/decision", gotStatus, gotClaim)
	}
	if gotSub != "beta" || gotParent != strconv.Itoa(l1ID) {
		t.Fatalf("승격 후 subpattern=%q parent_id=%q, want beta/%d", gotSub, gotParent, l1ID)
	}
	if !strings.Contains(gotSummary, "무용 클러스터 3행") {
		t.Fatalf("승격 후 summary 카운트 부재: %q", gotSummary)
	}

	var l1ApproveOut strings.Builder
	if code := knowledge.RunApprove(ctx, st, []string{"--id", strconv.Itoa(l1ID)}, nil, &l1ApproveOut); code != 0 {
		t.Fatalf("L1 approve exit = %d: %s", code, l1ApproveOut.String())
	}
	runAudit()
	l1 = l1Rows()
	if len(l1) != 2 {
		t.Fatalf("L1 승격 후 재실행 행 = %d, want 2(재관측 후보 1건): %+v", len(l1), l1)
	}
	byStatus := map[string]int{}
	for _, r := range l1 {
		s, _ := r[1].(string)
		byStatus[s]++
	}
	if byStatus["active"] != 1 || byStatus["pending"] != 1 {
		t.Fatalf("재관측 후보 상태 = %v, want active 1·pending 1", byStatus)
	}
	runAudit()
	if rows := l1Rows(); len(rows) != 2 {
		t.Fatalf("동일 재실행 L1 행 = %d, want 2(하루 1건 상한): %+v", len(rows), rows)
	}
}
