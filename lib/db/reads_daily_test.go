package db

import (
	"context"
	"testing"
	"time"
)

func TestDailyRecallCountsInvalidKind(t *testing.T) {
	var r *Repo
	if _, err := r.DailyRecallCounts(context.Background(), "bogus", 90); err == nil {
		t.Fatalf("err = nil, want 미지원 kind 오류")
	}
}

func TestDailyRecallCountsEmpty(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	cleanHeatTables(t, r, ctx)
	for _, kind := range []string{"recall", "write", "pair"} {
		got, err := r.DailyRecallCounts(ctx, kind, 90)
		if err != nil {
			t.Fatalf("%s 빈 조회: %v", kind, err)
		}
		if len(got) != 0 {
			t.Fatalf("%s 빈 조회 결과 %d건, want 0", kind, len(got))
		}
	}
}

func TestDailyRecallCountsRecallUTCBuckets(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	if err := r.EnsureSchemaV12(ctx); err != nil {
		t.Fatalf("EnsureSchemaV12: %v", err)
	}
	cleanHeatTables(t, r, ctx)
	now := time.Now().UTC()
	edgeLate := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.UTC).AddDate(0, 0, -3)
	edgeNext := edgeLate.Add(2 * time.Second)
	old := now.AddDate(0, 0, -91)
	recent := now.AddDate(0, 0, -89)
	for _, ts := range []time.Time{edgeLate, edgeNext, old, recent} {
		if _, err := r.pool.Exec(ctx,
			`INSERT INTO recall_events (knowledge_id, recalled_at) VALUES (1, $1)`, ts); err != nil {
			t.Fatalf("recall_events 삽입 %v: %v", ts, err)
		}
	}
	got, err := r.DailyRecallCounts(ctx, "recall", 90)
	if err != nil {
		t.Fatalf("DailyRecallCounts(recall): %v", err)
	}
	byDay := map[string]int{}
	for _, dc := range got {
		if dc.Day.Location() != time.UTC || dc.Day.Hour() != 0 || dc.Day.Minute() != 0 {
			t.Fatalf("버킷 %v가 UTC 자정 아님", dc.Day)
		}
		byDay[dc.Day.Format("2006-01-02")] += dc.Count
	}
	if byDay[edgeLate.UTC().Format("2006-01-02")] != 1 {
		t.Fatalf("UTC 23:59:59 일 버킷 = %v, want 1", byDay)
	}
	if byDay[edgeNext.UTC().Format("2006-01-02")] != 1 {
		t.Fatalf("UTC 00:00:01 일 버킷 = %v, want 1(다른 UTC 일로 분리)", byDay)
	}
	if _, ok := byDay[old.UTC().Format("2006-01-02")]; ok {
		t.Fatalf("90일 창 밖 이벤트 포함됨: %v", byDay)
	}
	if byDay[recent.UTC().Format("2006-01-02")] != 1 {
		t.Fatalf("89일 전 이벤트 누락: %v", byDay)
	}
}

func TestDailyRecallCountsWriteFullPeriod(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	cleanHeatTables(t, r, ctx)
	now := time.Now().UTC()
	hash := func(s string) string { return "t9-daily-" + s + "-" + now.Format("150405.000000000") }
	ids, err := r.InsertBatch(ctx, []map[string]any{
		{"kind": "knowledge", "topic": "토픽-t9-daily-a", "summary": "요약",
			"tags": ":a:", "confidence": 0.9, "content_hash": hash("a")},
		{"kind": "knowledge", "topic": "토픽-t9-daily-b", "summary": "요약",
			"tags": ":a:", "confidence": 0.9, "content_hash": hash("b")},
	})
	if err != nil || len(ids) < 2 {
		t.Fatalf("InsertBatch: ids=%v err=%v", ids, err)
	}
	ancient := now.AddDate(0, 0, -400)
	fresh := now.AddDate(0, 0, -1)
	for i, ts := range []time.Time{ancient, ancient.Add(time.Hour)} {
		if _, err := r.pool.Exec(ctx,
			`UPDATE knowledge SET ingested_at = $1 WHERE id = $2`, ts, ids[i]); err != nil {
			t.Fatalf("ingested_at 갱신: %v", err)
		}
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO knowledge (topic, summary, tags, confidence, content_hash, ingested_at)
		 VALUES ('토픽-t9-daily-fresh', '요약', ':a:', 0.9, $1, $2)`,
		hash("fresh"), fresh); err != nil {
		t.Fatalf("신규 쓰기 삽입: %v", err)
	}
	got, err := r.DailyRecallCounts(ctx, "write", 0)
	if err != nil {
		t.Fatalf("DailyRecallCounts(write): %v", err)
	}
	total := 0
	for _, dc := range got {
		total += dc.Count
	}
	if total < 2 {
		t.Fatalf("전체 기간 쓰기 총합 = %d, want >= 2(400일 전 포함)", total)
	}
	found := false
	for _, dc := range got {
		if dc.Day.Equal(utcDay(ancient)) && dc.Count >= 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("400일 전 버킷(2건) 없음: %+v", got)
	}
	got30, err := r.DailyRecallCounts(ctx, "write", 30)
	if err != nil {
		t.Fatalf("DailyRecallCounts(write, 30): %v", err)
	}
	for _, dc := range got30 {
		if dc.Day.Equal(utcDay(ancient)) {
			t.Fatalf("30일 창에 400일 전 버킷 포함: %+v", dc)
		}
	}
}

func TestDailyRecallCountsPairWindow(t *testing.T) {
	r := newTestRepo(t)
	ctx := context.Background()
	cleanHeatTables(t, r, ctx)
	now := time.Now().UTC()
	hash := "t9-daily-pair-" + now.Format("150405.000000000")
	ids, err := r.InsertBatch(ctx, []map[string]any{
		{"kind": "knowledge", "topic": "토픽-t9-daily-p", "summary": "요약",
			"tags": ":a:", "confidence": 0.9, "content_hash": hash},
	})
	if err != nil || len(ids) < 1 {
		t.Fatalf("InsertBatch: ids=%v err=%v", ids, err)
	}
	readHit := now.AddDate(0, 0, -5)
	readMiss := now.AddDate(0, 0, -3)
	readOut := now.AddDate(0, 0, -20)
	for _, ts := range []time.Time{readHit, readMiss, readOut} {
		if _, err := r.pool.Exec(ctx,
			`INSERT INTO read_events (ts, hits, zero, near, fallback, session)
			 VALUES ($1, 1, false, false, false, 't9-daily')`, ts); err != nil {
			t.Fatalf("read_events 삽입: %v", err)
		}
	}
	writeNear := readHit.Add(10 * time.Minute)
	writeFar := readMiss.Add(2 * time.Hour)
	if _, err := r.pool.Exec(ctx,
		`UPDATE knowledge SET ingested_at = $1 WHERE id = $2`, writeNear, ids[0]); err != nil {
		t.Fatalf("ingested_at 갱신: %v", err)
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO knowledge (topic, summary, tags, confidence, content_hash, ingested_at)
		 VALUES ('토픽-t9-daily-far', '요약', ':a:', 0.9, $1, $2)`,
		hash+"-far", writeFar); err != nil {
		t.Fatalf("원거리 쓰기 삽입: %v", err)
	}
	got, err := r.DailyRecallCounts(ctx, "pair", 14)
	if err != nil {
		t.Fatalf("DailyRecallCounts(pair): %v", err)
	}
	if len(got) != 1 || !got[0].Day.Equal(utcDay(readHit)) || got[0].Count != 1 {
		t.Fatalf("결합 버킷 = %+v, want 30분 내 쓰기 히트 1건만(%s)", got, utcDay(readHit))
	}
}

func cleanHeatTables(t *testing.T, r *Repo, ctx context.Context) {
	t.Helper()
	t.Cleanup(func() {
		for _, stmt := range []string{
			`DELETE FROM recall_events`,
			`DELETE FROM read_events WHERE session = 't9-daily'`,
			`DELETE FROM knowledge WHERE content_hash LIKE 't9-daily-%'`,
		} {
			if _, err := r.pool.Exec(context.Background(), stmt); err != nil {
				t.Fatalf("정리 %q: %v", stmt, err)
			}
		}
	})
	for _, stmt := range []string{
		`DELETE FROM recall_events`,
		`DELETE FROM read_events WHERE session = 't9-daily'`,
		`DELETE FROM knowledge WHERE content_hash LIKE 't9-daily-%'`,
	} {
		if _, err := r.pool.Exec(ctx, stmt); err != nil {
			t.Fatalf("초기화 %q: %v", stmt, err)
		}
	}
}

func utcDay(ts time.Time) time.Time {
	ts = ts.UTC()
	return time.Date(ts.Year(), ts.Month(), ts.Day(), 0, 0, 0, 0, time.UTC)
}
