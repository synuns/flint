package regression

import (
	"context"
	"strconv"
	"strings"
	"testing"
)

func mrr(rankedHits []int, want []int) float64 {
	wantSet := make(map[int]bool, len(want))
	for _, w := range want {
		wantSet[w] = true
	}
	for rank, h := range rankedHits {
		if wantSet[h] {
			return 1 / float64(rank+1)
		}
	}
	return 0
}

const metricsSessionPrefix = "reg-metrics-"

const metricsBaselineMRR = 1.0

const metricsBytesCap = 2048

func metricsParseIDs(s string) []int {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func TestRecallMetricsBaseline(t *testing.T) {
	if got := mrr([]int{7, 3}, []int{3}); got != 0.5 {
		t.Errorf("mrr 두 번째 순위 유효 히트 = %v, want 0.5", got)
	}
	if got := mrr([]int{1, 2}, []int{3}); got != 0 {
		t.Errorf("mrr 유효 히트 없음 = %v, want 0", got)
	}
	if got := mrr([]int{9}, []int{9}); got != 1 {
		t.Errorf("mrr 첫 순위 유효 히트 = %v, want 1", got)
	}

	if dsn := regTestDSN(); groundOpsGuardMatch(dsn) {
		t.Fatalf("metrics DSN이 운영 DSN(host:port·db 일치)과 충돌 — 엔진 격리 위반: %s", dsn)
	}
	pool := regDrillDB(t)
	defer pool.Close()
	ctx := context.Background()

	groundCleanup := groundSeed(t)
	defer groundCleanup()
	eventsCleanup := func() {
		if _, err := pool.Exec(ctx,
			`DELETE FROM read_events WHERE session LIKE '`+metricsSessionPrefix+`%'`); err != nil {
			t.Fatalf("read_events 청소: %v", err)
		}
		if _, err := pool.Exec(ctx,
			`DELETE FROM knowledge_reads WHERE session LIKE '`+metricsSessionPrefix+`%'`); err != nil {
			t.Fatalf("knowledge_reads 청소: %v", err)
		}
	}
	eventsCleanup()
	defer eventsCleanup()

	nameToID := make(map[string]int)
	topics, err := pool.Query(ctx,
		`SELECT id, topic FROM knowledge WHERE topic LIKE '`+groundTopicPrefix+`%'`)
	if err != nil {
		t.Fatalf("지식 id 조회: %v", err)
	}
	for topics.Next() {
		var id int
		var topic string
		if err := topics.Scan(&id, &topic); err != nil {
			t.Fatalf("지식 id 스캔: %v", err)
		}
		nameToID[strings.TrimPrefix(topic, groundTopicPrefix)] = id
	}
	topics.Close()

	cases := groundQueryCases()
	mrrSum := 0.0
	totalBytes := 0
	for _, qc := range cases {
		args := append(append([]string{}, qc.args...),
			"--session", metricsSessionPrefix+qc.name)
		out, code := regDrillRun(args...)
		if code != 0 {
			t.Fatalf("[%s] exit=%d, want 0; out=%s", qc.name, code, out)
		}
		var idsCSV string
		var evBytes int
		if err := pool.QueryRow(ctx,
			`SELECT ids, bytes FROM read_events WHERE session = $1`,
			metricsSessionPrefix+qc.name).Scan(&idsCSV, &evBytes); err != nil {
			t.Fatalf("[%s] read_events 회계 행 조회: %v", qc.name, err)
		}
		ranked := metricsParseIDs(idsCSV)
		wantIDs := make([]int, 0, len(qc.wantNames))
		for _, n := range qc.wantNames {
			if id, ok := nameToID[n]; ok {
				wantIDs = append(wantIDs, id)
			} else {
				t.Fatalf("[%s] 정답 이름의 지식 행 없음: %s", qc.name, n)
			}
		}
		score := mrr(ranked, wantIDs)
		mrrSum += score
		totalBytes += evBytes
		t.Logf("[%s] mrr=%.4f bytes=%d ranked=%v", qc.name, score, evBytes, ranked)
	}
	mean := mrrSum / float64(len(cases))
	t.Logf("recall_mrr_mean=%.6f read_bytes_total=%d", mean, totalBytes)

	if mean < metricsBaselineMRR-1e-9 {
		t.Errorf("MRR 기준선 하회: mean=%.6f want>=%.6f", mean, metricsBaselineMRR)
	}
	if totalBytes > metricsBytesCap {
		t.Errorf("주입 bytes 상한 초과: total=%d want<=%d", totalBytes, metricsBytesCap)
	}
}
