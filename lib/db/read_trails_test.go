package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestReadTrailPairs(t *testing.T) {
	r, scratch := taskRecSetup(t)
	ctx := context.Background()
	uniq := time.Now().UnixNano()
	t.Cleanup(func() {
		realExec(t, scratch, fmt.Sprintf(`DELETE FROM knowledge WHERE content_hash LIKE 'demo-trail-%%-%d'`, uniq))
	})

	labels := []string{"demo 릴리스 게이트 절차", "demo 릴리스 서명 절차", "demo 대시보드 스캔 절차",
		"demo 대시보드 대비 절차", "demo 브루 포뮬러 절차", "demo 도큐 링크 절차",
		"demo 브루 검수 절차", "demo 브루 병합 절차", "demo 무효 합성 절차"}
	recs := make([]map[string]any, 0, len(labels))
	for i, topic := range labels {
		rec := map[string]any{
			"kind": "knowledge", "topic": topic, "summary": "합성 데모 지식",
			"tags": ":demo:", "confidence": 0.8,
			"content_hash": fmt.Sprintf("demo-trail-k-%d-%d", i, uniq),
			"status":       "active", "claim": "procedure",
		}
		if i == len(labels)-1 {
			rec["invalid_at"] = time.Now()
		}
		recs = append(recs, rec)
	}
	ids, err := r.InsertBatch(ctx, recs)
	if err != nil {
		t.Fatalf("지식 시딩: %v", err)
	}
	a, b, c, d, e, f, g, h, x := ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], ids[6], ids[7], ids[8]
	read := func(session string, ks ...int) {
		if err := r.RecordKnowledgeReads(ctx, ks, session, "read"); err != nil {
			t.Fatalf("read 시딩(%s): %v", session, err)
		}
	}
	hot := func(session string, ks ...int) {
		if err := r.RecordKnowledgeReads(ctx, ks, session, "hot"); err != nil {
			t.Fatalf("hot 시딩(%s): %v", session, err)
		}
	}
	for _, s := range []string{"demo-s1", "demo-s2", "demo-s3"} {
		read(s, a, b)
	}
	read("demo-s4", c, d)
	read("demo-s5", c, d)
	read("demo-s6", c, d)
	read("demo-s7", e, f)
	read("demo-s8", e, f)
	read("demo-s9", a, x)
	read("demo-s10", a, x)
	read("demo-s11", a, x)
	read("demo-s12", a)
	hot("demo-hot1", g, h)
	hot("demo-hot2", g, h)
	hot("demo-hot3", g, h)
	hot("demo-hot4", e, f)

	got, err := r.ReadTrailPairs(ctx, 3)
	if err != nil {
		t.Fatalf("ReadTrailPairs(3): %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("min 3 쌍 수 = %d, want 2(hot 주입 3세션 쌍·2세션 쌍·invalid 쌍·단독 제외): %+v", len(got), got)
	}
	if got[0].A != a || got[0].B != b || got[0].Sessions != 3 ||
		got[0].TopicA != labels[0] || got[0].TopicB != labels[1] {
		t.Fatalf("첫 쌍 = %+v, want (%d,%d) Sessions 3·토픽 정합", got[0], a, b)
	}
	if got[1].A != c || got[1].B != d || got[1].Sessions != 3 {
		t.Fatalf("둘째 쌍 = %+v, want (%d,%d) Sessions 3", got[1], c, d)
	}

	wide, err := r.ReadTrailPairs(ctx, 2)
	if err != nil {
		t.Fatalf("ReadTrailPairs(2): %v", err)
	}
	if len(wide) != 3 {
		t.Fatalf("min 2 결과 수 = %d, want 3(hot 주입 전용 쌍 미집계): %+v", len(wide), wide)
	}
	if wide[2].A != e || wide[2].B != f || wide[2].Sessions != 2 {
		t.Fatalf("min 2 말미 쌍 = %+v, want (%d,%d) Sessions 2(hot 세션 미가산)", wide[2], e, f)
	}
	if none, err := r.ReadTrailPairs(ctx, 4); err != nil || none != nil {
		t.Fatalf("min 4 결과 = (%+v, %v), want (nil, nil)", none, err)
	}

	for _, s := range []string{"demo-s1", "demo-s2", "demo-s3"} {
		read(s, c, d)
	}
	got, err = r.ReadTrailPairs(ctx, 3)
	if err != nil {
		t.Fatalf("증분 후 조회: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("상한 검증 결과 수 = %d, want 3(6쌍 중 상위): %+v", len(got), got)
	}
	expect := []struct {
		a, b, sessions int
	}{{c, d, 6}, {a, b, 3}, {a, c, 3}}
	for i, pair := range expect {
		if got[i].A != pair.a || got[i].B != pair.b || got[i].Sessions != pair.sessions {
			t.Fatalf("동률 순서[%d] = %+v, want (%d,%d,%d) — Sessions DESC·A ASC·B ASC", i, got[i], pair.a, pair.b, pair.sessions)
		}
	}
}
