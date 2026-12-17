package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
)

func TestCurationClusters(t *testing.T) {
	r, scratch := taskRecSetup(t)
	ctx := context.Background()
	uniq := time.Now().UnixNano()
	t.Cleanup(func() {
		realExec(t, scratch, fmt.Sprintf(`DELETE FROM knowledge WHERE content_hash LIKE 'demo-%%-%d'`, uniq))
	})

	addGroup := func(prefix, tags, claim string, targets, sibs, supersededIdx int) []int {
		recs := make([]map[string]any, 0, targets*(1+sibs))
		for i := 0; i < targets; i++ {
			topic := fmt.Sprintf("demo %s %d %d", prefix, i, uniq)
			recs = append(recs, map[string]any{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무용 행",
				"tags": tags, "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-t-%s-%d-%d", prefix, i, uniq),
				"status":       "active", "claim": claim,
			})
			for s := 0; s < sibs; s++ {
				sib := map[string]any{
					"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
					"tags": ":demo:", "confidence": 0.7,
					"content_hash": fmt.Sprintf("demo-s-%s-%d-%d-%d", prefix, i, s, uniq),
					"status":       "active", "claim": "event",
				}
				if supersededIdx >= 0 && i == supersededIdx && s == 0 {
					sib["superseded_by"] = 1
				} else {
					sib["invalid_at"] = time.Now()
				}
				recs = append(recs, sib)
			}
		}
		ids, err := r.InsertBatch(ctx, recs)
		if err != nil {
			t.Fatalf("시딩(%s): %v", prefix, err)
		}
		targetIDs := make([]int, 0, len(ids)/(1+sibs))
		for i := 0; i < len(ids); i += 1 + sibs {
			targetIDs = append(targetIDs, ids[i])
			sib := ids[i+1 : i+1+sibs]
			if err := r.BumpRecallScores(ctx, sib); err != nil {
				t.Fatalf("형제 회상: %v", err)
			}
		}
		return targetIDs
	}
	expectHook := addGroup("hook", ":hook:", "event", 4, 2, 1)
	expectMcp := addGroup("mcp", ":mcp:", "event", 6, 2, -1)
	expectManual := addGroup("manual", ":demo:", "decision", 1, 2, -1)
	addGroup("lowbad", ":hook:", "fact", 4, 1, -1)

	topic := fmt.Sprintf("demo 회상된 활성 %d", uniq)
	extra, err := r.InsertBatch(ctx, []map[string]any{
		{"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
			"tags": ":demo:", "confidence": 0.7,
			"content_hash": fmt.Sprintf("demo-recalled-sib-%d", uniq),
			"status":       "active", "claim": "event", "invalid_at": time.Now()},
		{"kind": "knowledge", "topic": topic, "summary": "합성 데모 회상된 행",
			"tags": ":hook:", "confidence": 0.7,
			"content_hash": fmt.Sprintf("demo-recalled-%d", uniq),
			"status":       "active", "claim": "event"},
		{"kind": "knowledge", "topic": fmt.Sprintf("demo 형제 없는 활성 %d", uniq), "summary": "합성 데모",
			"tags": ":hook:", "confidence": 0.7,
			"content_hash": fmt.Sprintf("demo-orphan-%d", uniq),
			"status":       "active", "claim": "event"},
	})
	if err != nil {
		t.Fatalf("추가 시딩: %v", err)
	}
	if err := r.BumpRecallScores(ctx, []int{extra[0], extra[1]}); err != nil {
		t.Fatalf("회상 시딩: %v", err)
	}

	got, err := r.CurationClusters(ctx, 3, 2)
	if err != nil {
		t.Fatalf("CurationClusters: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("클러스터 수 = %d, want 2(manual 1행·자기회상행·고아·minBad 미달 제외): %+v", len(got), got)
	}
	if got[0].Source != "mcp" || got[0].Claim != "event" || got[0].Count != 6 || got[0].BadRecall != 12 {
		t.Fatalf("첫 클러스터 = %+v, want mcp×event Count 6·BadRecall 12(Count DESC 정렬)", got[0])
	}
	if got[1].Source != "hook" || got[1].Claim != "event" || got[1].Count != 4 || got[1].BadRecall != 8 {
		t.Fatalf("둘째 클러스터 = %+v, want hook×event Count 4·BadRecall 8", got[1])
	}
	if len(got[0].Evidence) != 5 || len(got[0].EvidenceTopics) != 5 {
		t.Fatalf("Evidence/Topics 상한 위반: %v / %v, want 5건", got[0].Evidence, got[0].EvidenceTopics)
	}
	for i := 1; i < len(got[0].Evidence); i++ {
		if got[0].Evidence[i-1] >= got[0].Evidence[i] {
			t.Fatalf("Evidence 비오름차순: %v", got[0].Evidence)
		}
		if got[0].EvidenceTopics[i-1] >= got[0].EvidenceTopics[i] {
			t.Fatalf("EvidenceTopics 비오름차순: %v", got[0].EvidenceTopics)
		}
	}
	for i := 0; i < 5; i++ {
		if want := fmt.Sprintf("demo mcp %d %d", i, uniq); got[0].EvidenceTopics[i] != want {
			t.Fatalf("mcp EvidenceTopics[%d] = %q, want %q", i, got[0].EvidenceTopics[i], want)
		}
	}
	if len(got[1].Evidence) != 4 || len(got[1].EvidenceTopics) != 4 {
		t.Fatalf("hook Evidence/Topics 수 = %d/%d, want 4", len(got[1].Evidence), len(got[1].EvidenceTopics))
	}
	for i, id := range expectMcp {
		if i < 5 && got[0].Evidence[i] != id {
			t.Fatalf("mcp Evidence[%d] = %d, want %d", i, got[0].Evidence[i], id)
		}
	}
	for i, id := range expectHook {
		if got[1].Evidence[i] != id {
			t.Fatalf("hook Evidence[%d] = %d, want %d", i, got[1].Evidence[i], id)
		}
	}

	all, err := r.CurationClusters(ctx, 0, 2)
	if err != nil || len(all) != 3 {
		t.Fatalf("minCount 0 전체 조회 = (%d 클러스터, %v), want 3(minBad 2 → lowbad 제외)", len(all), err)
	}
	var manual *db.CurationCluster
	for i := range all {
		if all[i].Source == "manual" {
			manual = &all[i]
		}
	}
	if manual == nil || manual.Claim != "decision" || manual.Count != 1 || len(manual.Evidence) != 1 || manual.Evidence[0] != expectManual[0] {
		t.Fatalf("manual 클러스터 = %+v, want source 유도 부재 시 manual×decision 1행", manual)
	}
	if manual.EvidenceTopics[0] != fmt.Sprintf("demo manual 0 %d", uniq) {
		t.Fatalf("manual EvidenceTopics = %v, want 시드 토픽", manual.EvidenceTopics)
	}
	if none, err := r.CurationClusters(ctx, 7, 2); err != nil || len(none) != 0 {
		t.Fatalf("minCount 7 초과 조회 = (%d 클러스터, %v), want 0", len(none), err)
	}

	low, err := r.CurationClusters(ctx, 0, 1)
	if err != nil || len(low) != 4 {
		t.Fatalf("minBad 1 조회 = (%d 클러스터, %v), want 4(형제 1행 lowbad 합류)", len(low), err)
	}
	var lowbad *db.CurationCluster
	for i := range low {
		if low[i].Source == "hook" && low[i].Claim == "fact" {
			lowbad = &low[i]
		}
	}
	if lowbad == nil || lowbad.Count != 4 {
		t.Fatalf("lowbad 클러스터 = %+v, want hook×fact Count 4(minBad 1에서만 합류)", lowbad)
	}
}

func TestCurationClustersLimit(t *testing.T) {
	r, scratch := taskRecSetup(t)
	ctx := context.Background()
	uniq := time.Now().UnixNano()
	t.Cleanup(func() {
		realExec(t, scratch, fmt.Sprintf(`DELETE FROM knowledge WHERE content_hash LIKE 'demo-%%-%d'`, uniq))
	})

	recs := make([]map[string]any, 0, 25*3)
	for i := 0; i < 25; i++ {
		topic := fmt.Sprintf("demo lim %d %d", i, uniq)
		recs = append(recs,
			map[string]any{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무용 행",
				"tags": ":hook:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-lim-t-%d-%d", i, uniq),
				"status":       "active", "claim": "event",
			},
			map[string]any{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
				"tags": ":demo:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-lim-s1-%d-%d", i, uniq),
				"status":       "active", "claim": "event", "invalid_at": time.Now(),
			},
			map[string]any{
				"kind": "knowledge", "topic": topic, "summary": "합성 데모 무효 형제",
				"tags": ":demo:", "confidence": 0.7,
				"content_hash": fmt.Sprintf("demo-lim-s2-%d-%d", i, uniq),
				"status":       "active", "claim": "event", "invalid_at": time.Now(),
			})
	}
	ids, err := r.InsertBatch(ctx, recs)
	if err != nil {
		t.Fatalf("시딩: %v", err)
	}
	for i := 0; i < len(ids); i += 3 {
		if err := r.BumpRecallScores(ctx, []int{ids[i+1], ids[i+2]}); err != nil {
			t.Fatalf("형제 회상: %v", err)
		}
	}

	got, err := r.CurationClusters(ctx, 1, 2)
	if err != nil {
		t.Fatalf("CurationClusters: %v", err)
	}
	if len(got) != 1 || got[0].Source != "hook" || got[0].Claim != "event" {
		t.Fatalf("클러스터 = %+v, want hook×event 1건", got)
	}
	if got[0].Count != 20 {
		t.Fatalf("Count = %d, want 20(전역 스캔 LIMIT — 25행 시드 상한)", got[0].Count)
	}
	if len(got[0].Evidence) != 5 || len(got[0].EvidenceTopics) != 5 {
		t.Fatalf("Evidence/Topics = %d/%d, want 상한 5", len(got[0].Evidence), len(got[0].EvidenceTopics))
	}
	if got[0].EvidenceTopics[0] != fmt.Sprintf("demo lim 0 %d", uniq) {
		t.Fatalf("EvidenceTopics[0] = %q, want 첫 후보 토픽", got[0].EvidenceTopics[0])
	}
}
