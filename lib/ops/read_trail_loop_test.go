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

type readTrailLoopStore struct {
	*curationLoopStore
}

func (s *readTrailLoopStore) ReadTrailPairs(ctx context.Context, minSessions int) ([]db.ReadTrail, error) {
	return s.repo.ReadTrailPairs(ctx, minSessions)
}

func (s *readTrailLoopStore) DupRowByHash(ctx context.Context, hash string) (knowledge.DupMeta, bool, error) {
	id, topic, state, exists, err := s.repo.DupRowByHash(ctx, hash)
	return knowledge.DupMeta{ID: id, Topic: topic, State: state}, exists, err
}

type readTrailAuditJSON struct {
	Status string `json:"status"`
	Min    int    `json:"min"`
	Count  int    `json:"count"`
	Pairs  *[]struct {
		A        int    `json:"a"`
		B        int    `json:"b"`
		TopicA   string `json:"topic_a"`
		TopicB   string `json:"topic_b"`
		Sessions int    `json:"sessions"`
	} `json:"pairs"`
	Summary string `json:"summary"`
}

func TestReadTrailLoopEndToEnd(t *testing.T) {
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
	st := &readTrailLoopStore{curationLoopStore: &curationLoopStore{reportSlowStore: &reportSlowStore{repo: repo, pool: pool}}}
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
	seedPair := func(topicA, topicB string, sessions []string) (int, int) {
		t.Helper()
		ids, ierr := st.InsertBatch(ctx, []map[string]any{
			{
				"kind": "knowledge", "topic": topicA, "summary": "합성 데모 이정표 지식",
				"tags": ":demo:", "confidence": 0.8,
				"content_hash": fmt.Sprintf("demo-trail-a-%s-%d", topicA, uniq),
				"status":       "active", "claim": "procedure",
			},
			{
				"kind": "knowledge", "topic": topicB, "summary": "합성 데모 이정표 지식",
				"tags": ":demo:", "confidence": 0.8,
				"content_hash": fmt.Sprintf("demo-trail-b-%s-%d", topicB, uniq),
				"status":       "active", "claim": "procedure",
			},
		})
		if ierr != nil {
			t.Fatalf("시딩: %v", ierr)
		}
		for _, s := range sessions {
			if rerr := repo.RecordKnowledgeReads(ctx, ids, "demo-"+s, "read"); rerr != nil {
				t.Fatalf("read 이벤트 시딩 %s: %v", s, rerr)
			}
		}
		return ids[0], ids[1]
	}

	runTrails := func() readTrailAuditJSON {
		t.Helper()
		var out strings.Builder
		if code := RunMaintain(ctx, st, []string{"--read-trails"}, nil, &out); code != 0 {
			t.Fatalf("read-trails exit = %d: %s", code, out.String())
		}
		var got readTrailAuditJSON
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &got); err != nil {
			t.Fatalf("JSON 파싱: %v — %s", err, out.String())
		}
		return got
	}

	candidateRows := func() [][]any {
		t.Helper()
		rows, qerr := st.Query(ctx,
			`SELECT id, status, claim, payload->'axes'->>'kind',
			        payload->'axes'->'ids'->>0, payload->'axes'->'ids'->>1, payload->>'sessions'
			 FROM knowledge WHERE topic LIKE '탐색 이정표: %'`)
		if qerr != nil {
			t.Fatalf("이정표 후보 조회: %v", qerr)
		}
		return rows
	}

	topicA := fmt.Sprintf("릴리스 게이트 절차 데모 %d", uniq)
	topicB := fmt.Sprintf("릴리스 서명 절차 데모 %d", uniq)
	aID, bID := seedPair(topicA, topicB, []string{"s1", "s2", "s3"})
	if err := repo.RecordKnowledgeReads(ctx, []int{aID, bID}, "demo-hots0", "hot"); err != nil {
		t.Fatalf("hot 주입 시딩: %v", err)
	}

	first := runTrails()
	if first.Status != "read-trails" || first.Min != 3 {
		t.Fatalf("응답 스키마 변동: status=%q min=%d", first.Status, first.Min)
	}
	if first.Count != 1 || first.Pairs == nil || len(*first.Pairs) != 1 {
		t.Fatalf("pairs = %d건, want 1: %+v", first.Count, first.Pairs)
	}
	p := (*first.Pairs)[0]
	if p.A != aID || p.B != bID || p.TopicA != topicA || p.TopicB != topicB || p.Sessions != 3 {
		t.Fatalf("pairs[0] = %+v, want (%d, %d, 3세션)", p, aID, bID)
	}
	if first.Summary == "" {
		t.Fatal("summary 부재")
	}

	cand := candidateRows()
	if len(cand) != 1 {
		t.Fatalf("탐색 이정표 후보 = %d행, want 1: %+v", len(cand), cand)
	}
	gotStatus, _ := cand[0][1].(string)
	gotClaim, _ := cand[0][2].(string)
	gotKind, _ := cand[0][3].(string)
	gotA, _ := cand[0][4].(string)
	gotB, _ := cand[0][5].(string)
	gotSessions, _ := cand[0][6].(string)
	if gotStatus != "pending" || gotClaim != "decision" {
		t.Fatalf("후보 status=%q claim=%q, want pending/decision", gotStatus, gotClaim)
	}
	if gotKind != "read-trail" {
		t.Fatalf("후보 axes.kind = %q, want read-trail", gotKind)
	}
	if gotA != fmt.Sprint(aID) || gotB != fmt.Sprint(bID) {
		t.Fatalf("후보 axes.ids = (%q, %q), want (%d, %d)", gotA, gotB, aID, bID)
	}
	if gotSessions != "3" {
		t.Fatalf("후보 sessions = %q, want 3", gotSessions)
	}
	wantTopic := fmt.Sprintf("탐색 이정표: %s · %s", topicA, topicB)
	topicRows, qerr := st.Query(ctx, `SELECT topic FROM knowledge WHERE id = $1`, cand[0][0])
	if qerr != nil || len(topicRows) != 1 {
		t.Fatalf("후보 topic 조회: %v", qerr)
	}
	gotTopic, _ := topicRows[0][0].(string)
	if gotTopic != wantTopic {
		t.Fatalf("후보 topic = %q, want %q", gotTopic, wantTopic)
	}

	runTrails()
	if rows := candidateRows(); len(rows) != 1 {
		t.Fatalf("재실행 후보 = %d행, want 1(멱등)", len(rows))
	}

	topicC := fmt.Sprintf("대시보드 검증 절차 데모 %d", uniq)
	topicD := fmt.Sprintf("대시보드 대비 절차 데모 %d", uniq)
	cID, dID := seedPair(topicC, topicD, []string{"t1", "t2"})
	for _, s := range []string{"demo-hots1", "demo-hots2", "demo-hots3"} {
		if err := repo.RecordKnowledgeReads(ctx, []int{cID, dID}, s, "hot"); err != nil {
			t.Fatalf("hot 주입 시딩 %s: %v", s, err)
		}
	}

	third := runTrails()
	if third.Count != 1 || third.Pairs == nil || len(*third.Pairs) != 1 {
		t.Fatalf("2세션 쌍·hot 주입 3세션 추가 후 pairs = %d건, want 1(임계 미달·hot 주입 제외): %+v", third.Count, third.Pairs)
	}
	afterRows := candidateRows()
	if len(afterRows) != 1 {
		t.Fatalf("2세션 쌍·hot 주입 3세션 추가 후 후보 = %d행, want 1(신규 후보 없음)", len(afterRows))
	}
	if fmt.Sprint(afterRows[0][0]) != fmt.Sprint(cand[0][0]) || afterRows[0][1] != cand[0][1] {
		t.Fatalf("기존 후보 불변 위반: %+v vs %+v", afterRows[0], cand[0])
	}
	if third.Min != 3 || third.Status != "read-trails" {
		t.Fatalf("재실행 응답 스키마 변동: %+v", third)
	}

	if code := RunMaintain(ctx, st, []string{"--wat"}, nil, &strings.Builder{}); code != 3 {
		t.Fatalf("기존 maintain usage 회귀: exit = %d, want 3", code)
	}
}
