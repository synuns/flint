package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestClusterSubgroups(t *testing.T) {
	r, scratch := taskRecSetup(t)
	ctx := context.Background()
	uniq := time.Now().UnixNano()
	t.Cleanup(func() {
		realExec(t, scratch, fmt.Sprintf(`DELETE FROM knowledge WHERE content_hash LIKE 'demo-%%-%d'`, uniq))
	})

	type row struct {
		topic   string
		tags    string
		claim   string
		sibling int
	}
	seed := func(rows []row) {
		recs := make([]map[string]any, 0, len(rows)*3)
		for i, rw := range rows {
			recs = append(recs, map[string]any{
				"kind": "knowledge", "topic": rw.topic, "summary": "합성 데모 무용 행",
				"tags": rw.tags, "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-t-%s-%d-%d", rw.claim, i, uniq),
				"status":       "active", "claim": rw.claim,
			})
			for j := 0; j < rw.sibling; j++ {
				sib := map[string]any{
					"kind": "knowledge", "topic": rw.topic, "summary": "합성 데모 무효 형제",
					"tags": ":demo:", "confidence": 0.7,
					"content_hash": fmt.Sprintf("demo-s-%s-%d-%d-%d", rw.claim, i, j, uniq),
					"status":       "active", "claim": "event",
				}
				if i == 0 && j == 0 {
					sib["superseded_by"] = 1
				} else {
					sib["invalid_at"] = time.Now()
				}
				recs = append(recs, sib)
			}
		}
		ids, err := r.InsertBatch(ctx, recs)
		if err != nil {
			t.Fatalf("시딩: %v", err)
		}
		sibIDs := make([]int, 0, len(recs))
		for i, rw := range rows {
			base := 0
			for k := 0; k < i; k++ {
				base += rows[k].sibling + 1
			}
			for j := 0; j < rw.sibling; j++ {
				sibIDs = append(sibIDs, ids[base+1+j])
			}
			_ = rw
		}
		if len(sibIDs) > 0 {
			if err := r.BumpRecallScores(ctx, sibIDs); err != nil {
				t.Fatalf("형제 회상: %v", err)
			}
		}
	}

	seed([]row{
		{"릴리스 게이트 확인", ":hook:", "event", 2},
		{"릴리스 게이트 절차", ":hook:", "event", 2},
		{"릴리스 서명 누락", ":hook:", "event", 2},
		{"대시보드 검증 절차", ":hook:", "event", 2},
		{"대시보드 스캔", ":hook:", "event", 2},
		{"대시보드 대비", ":hook:", "event", 2},
		{"특이 케이스 점검", ":hook:", "event", 1},
		{"특이 재현 확인", ":hook:", "event", 1},
		{"특이 재발 검사", ":hook:", "event", 1},
		{"릴리스 게이트 타소스", ":mcp:", "event", 1},
		{"단일 릴리스 확인", ":hook:", "case2", 1},
		{"단일 릴리스 절차", ":hook:", "case2", 1},
		{"단일 릴리스 마무리", ":hook:", "case2", 1},
		{"파편 릴리스", ":hook:", "case3", 1},
		{"파편 대시보드", ":hook:", "case3", 1},
		{"파편 검증", ":hook:", "case3", 1},
		{"릴리스 게이트 절차", ":hook:", "case4", 1},
		{"릴리스 서명 절차", ":hook:", "case4", 1},
		{"릴리스 배포 절차", ":hook:", "case4", 1},
		{"대시보드 스캔 절차", ":hook:", "case4", 1},
		{"대시보드 대비 절차", ":hook:", "case4", 1},
		{"대시보드 검증 절차", ":hook:", "case4", 1},
	})

	got, err := r.ClusterSubgroups(ctx, "hook", "event", 2, 3)
	if err != nil {
		t.Fatalf("ClusterSubgroups: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("그룹 수 = %d, want 2: %+v", len(got), got)
	}
	if got[0].Pattern != "대시보드" || got[0].Count != 3 {
		t.Fatalf("첫 그룹 = %+v, want 대시보드 Count 3(커버 동률 단어 오름차순)", got[0])
	}
	if got[1].Pattern != "릴리스" || got[1].Count != 3 {
		t.Fatalf("둘째 그룹 = %+v, want 릴리스 Count 3", got[1])
	}
	if fmt.Sprint(got[1].Topics) != fmt.Sprint([]string{"릴리스 게이트 확인", "릴리스 게이트 절차", "릴리스 서명 누락"}) {
		t.Fatalf("릴리스 Topics = %v — bad=1 행(minBad 2 미달)·mcp 소스 행 제외 확인", got[1].Topics)
	}
	if fmt.Sprint(got[0].Topics) != fmt.Sprint([]string{"대시보드 검증 절차", "대시보드 스캔", "대시보드 대비"}) {
		t.Fatalf("대시보드 Topics = %v, want id 순서", got[0].Topics)
	}
	wide, err := r.ClusterSubgroups(ctx, "hook", "event", 1, 3)
	if err != nil || len(wide) != 3 || wide[2].Pattern != "특이" || wide[2].Count != 3 {
		t.Fatalf("minBad 1 → %+v, want 3그룹(특이 bad=1 결집 포함·사전순 말미)", wide)
	}

	if one, err := r.ClusterSubgroups(ctx, "hook", "case2", 1, 3); err != nil || one != nil {
		t.Fatalf("단일 결집 = (%+v, %v), want (nil, nil) — 분할 없음", one, err)
	}
	if frag, err := r.ClusterSubgroups(ctx, "hook", "case3", 1, 3); err != nil || frag != nil {
		t.Fatalf("파편 클러스터 = (%+v, %v), want (nil, nil)", frag, err)
	}
	dom, err := r.ClusterSubgroups(ctx, "hook", "case4", 1, 3)
	if err != nil {
		t.Fatalf("지배 케이스 조회: %v", err)
	}
	if len(dom) != 2 {
		t.Fatalf("지배 단어 케이스 그룹 수 = %d, want 2(절차 100%% 앵커 제외): %+v", len(dom), dom)
	}
	for _, g := range dom {
		if g.Pattern == "절차" {
			t.Fatalf("지배 단어가 앵커로 반환됨: %+v", g)
		}
	}

	seed([]row{
		{"브루 빌드 확인", ":hook:", "case5", 1},
		{"브루 포뮬러 점검", ":hook:", "case5", 1},
		{"브루 업그레이드 검사", ":hook:", "case5", 1},
		{"폴백 토큰 점검", ":hook:", "case5", 1},
		{"폴백 오탈자 검사", ":hook:", "case5", 1},
		{"폴백 재현 확인", ":hook:", "case5", 1},
		{"도큐 문법 확인", ":hook:", "case5", 1},
		{"도큐 링크 점검", ":hook:", "case5", 1},
		{"도큐 각주 검사", ":hook:", "case5", 1},
	})
	capGot, err := r.ClusterSubgroups(ctx, "hook", "case5", 1, 3)
	if err != nil {
		t.Fatalf("상한 케이스 조회: %v", err)
	}
	if len(capGot) != 3 {
		t.Fatalf("앵커 상한 = %d, want 3(커버 4결집 중 상위 3): %+v", len(capGot), capGot)
	}
	if empty, err := r.ClusterSubgroups(ctx, "hook", "case5", 1, 10); err != nil || empty != nil {
		t.Fatalf("minGroup 과다 = (%+v, %v), want (nil, nil)", empty, err)
	}
}
