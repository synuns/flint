package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestGapQueryClusters(t *testing.T) {
	r, scratch := taskRecSetup(t)
	ctx := context.Background()
	uniq := time.Now().UnixNano()
	t.Cleanup(func() {
		realExec(t, scratch, fmt.Sprintf(`DELETE FROM knowledge WHERE content_hash LIKE 'demo-gap-%%-%d'`, uniq))
	})

	queries := []string{
		"릴리스 게이트 확인", "릴리스 서명 확인", "릴리스 태그 확인",
		"릴리스 배포 확인", "릴리스 포뮬러 확인", "릴리스 되돌리기 확인",
		"대시보드 스캔 확인", "대시보드 대비 확인", "대시보드 렌더 확인",
		"브루 포뮬러 확인", "도큐 링크 확인", "시드 오탈자 확인",
		"폴백 재현 확인", "플러그 경로 확인", "환경 포트 확인",
	}
	recs := make([]map[string]any, 0, len(queries)+1)
	for i, q := range queries {
		recs = append(recs, map[string]any{
			"kind": "knowledge", "topic": "격차 후보: " + q, "summary": "합성 데모 회상 실패 질의",
			"tags": ":gap-candidate:", "confidence": 0.5,
			"content_hash": fmt.Sprintf("demo-gap-t-%d-%d", i, uniq),
			"status":       "pending", "claim": "event",
		})
	}
	recs = append(recs, map[string]any{
		"kind": "knowledge", "topic": "격차 후보: 릴리스 업그레이드 확인", "summary": "합성 데모 active 행",
		"tags": ":gap-candidate:", "confidence": 0.5,
		"content_hash": fmt.Sprintf("demo-gap-active-%d", uniq),
		"status":       "active", "claim": "event",
	})
	ids, err := r.InsertBatch(ctx, recs)
	if err != nil {
		t.Fatalf("시딩: %v", err)
	}

	got, err := r.GapQueryClusters(ctx, 3)
	if err != nil {
		t.Fatalf("GapQueryClusters: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("클러스터 수 = %d, want 2(파편 6행 미달·active 제외): %+v", len(got), got)
	}
	if got[0].Anchor != "릴리스" || got[0].Count != 6 {
		t.Fatalf("첫 클러스터 = %+v, want 릴리스 Count 6(커버 DESC)", got[0])
	}
	if len(got[0].Queries) != 6 {
		t.Fatalf("릴리스 Queries 수 = %d, want 6(active 행 미포함)", len(got[0].Queries))
	}
	for i, q := range queries[:6] {
		if got[0].Queries[i] != q {
			t.Fatalf("릴리스 Queries[%d] = %q, want %q(절두 제거·id 순서)", i, got[0].Queries[i], q)
		}
	}
	if len(got[0].Evidence) != 5 {
		t.Fatalf("Evidence 상한 위반: %v, want 5건", got[0].Evidence)
	}
	for i := 1; i < len(got[0].Evidence); i++ {
		if got[0].Evidence[i-1] >= got[0].Evidence[i] {
			t.Fatalf("Evidence 비오름차순: %v", got[0].Evidence)
		}
	}
	for i, id := range ids[:5] {
		if got[0].Evidence[i] != id {
			t.Fatalf("Evidence[%d] = %d, want %d", i, got[0].Evidence[i], id)
		}
	}
	if got[1].Anchor != "대시보드" || got[1].Count != 3 || len(got[1].Evidence) != 3 {
		t.Fatalf("둘째 클러스터 = %+v, want 대시보드 Count 3·Evidence 3", got[1])
	}
	for _, g := range got {
		if g.Anchor == "확인" {
			t.Fatalf("지배 단어가 앵커로 반환됨(전 질의 공통 100%%): %+v", g)
		}
	}

	if none, err := r.GapQueryClusters(ctx, 7); err != nil || none != nil {
		t.Fatalf("minGroup 과다 = (%+v, %v), want (nil, nil)", none, err)
	}
}

func TestGapQueryClustersEmpty(t *testing.T) {
	r, _ := taskRecSetup(t)
	got, err := r.GapQueryClusters(context.Background(), 3)
	if err != nil {
		t.Fatalf("빈 상태 조회: %v", err)
	}
	if got != nil {
		t.Fatalf("빈 상태 결과 = %+v, want nil", got)
	}
}
