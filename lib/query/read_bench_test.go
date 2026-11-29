package query

import (
	"fmt"
	"testing"
)

const benchRerankRows = 500

var benchRerankQuery = "데모 프로젝트 배포 파이프라인 rollout 단계 최적화 계획"

var benchKoFiller = []string{
	"회의록", "스프린트", "마일스톤", "장애 대응", "릴리즈 노트",
	"코드 리뷰", "모니터링", "문서 정리", "가이드 초안", "체크리스트",
}

var benchEnFiller = []string{
	"release", "pipeline", "runbook", "checklist", "incident",
	"rollback", "deploy", "review", "dashboard", "canary",
}

func benchRerankTopic(i, n int) string {
	if i == n-1 {
		return "데모 프로젝트 배포 파이프라인 rollout 단계 최적화 계획 확정"
	}
	if i%4 == 0 {
		return fmt.Sprintf("데모 프로젝트 %s %s 메모 %d", benchKoFiller[i%10], benchEnFiller[i%10], i%100)
	}
	if i%3 == 0 {
		return fmt.Sprintf("ｒｏｌｌｏｕｔ ｐｌａｎ %s %d", benchKoFiller[i%10], i%100)
	}
	return fmt.Sprintf("%s %s 기록 %d", benchKoFiller[i%10], benchEnFiller[i%10], i%100)
}

func benchRerankSummary(i int) string {
	return fmt.Sprintf("%s와 %s 항목을 %d번째 스프린트에서 점검했다. 다음 회의까지 초안을 정리한다.",
		benchKoFiller[(i+3)%10], benchEnFiller[(i+5)%10], i%90+1)
}

func benchRerankRowsFixture(n int) [][]any {
	rows := make([][]any, n)
	for i := 0; i < n; i++ {
		rows[i] = []any{
			int64(i + 1),
			benchRerankTopic(i, n),
			benchRerankSummary(i),
			":demo:bench:",
			"demo-team",
			"demo.example",
			"",
			0.5 + float64(i%5)/10,
			"",
			"active",
			int64(i % 7),
		}
	}
	return rows
}

func resetRerankGlobals(t testing.TB) {
	prev := recallCounts
	recallCounts = nil
	t.Cleanup(func() { recallCounts = prev })
}

func TestRerankBenchCoversProductionPath(t *testing.T) {
	resetRerankGlobals(t)
	tokens := TokenizeQuery(benchRerankQuery)
	if len(tokens) != 8 {
		t.Fatalf("토큰 %d개, want 8: %v", len(tokens), tokens)
	}
	rows := benchRerankRowsFixture(benchRerankRows)
	for i, row := range rows {
		if len(row) != len(readColumns) {
			t.Fatalf("행 %d 열 수 %d, want %d(readColumns)", i, len(row), len(readColumns))
		}
	}
	firstBefore := fmt.Sprint(rows[0][0])

	ReorderByFallbackCount(rows, tokens)

	firstAfter := fmt.Sprint(rows[0][0])
	if firstAfter == firstBefore {
		t.Fatalf("재순위 후 첫 행 불변(id=%s) — 재순위 경로 미활성", firstAfter)
	}
	seen := map[string]int{}
	for _, row := range rows {
		seen[fmt.Sprint(row[0])]++
	}
	if len(seen) != benchRerankRows {
		t.Fatalf("재순위 후 행 집합 변형: 고유 id %d, want %d", len(seen), benchRerankRows)
	}
	top := rows[0]
	m := fallbackMatchCount(tokens, top[1].(string), top[2].(string))
	if m < 2 {
		t.Fatalf("재순위 후 최상위 행 매칭 토큰 %d, want >=2(RRF match 신호 상위)", m)
	}
}

func BenchmarkReorderByFallbackCount(b *testing.B) {
	resetRerankGlobals(b)
	tokens := tokenizeQuery(benchRerankQuery)
	rows := benchRerankRowsFixture(benchRerankRows)
	orig := make([][]any, len(rows))
	copy(orig, rows)
	ReorderByFallbackCount(rows, tokens)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copy(rows, orig)
		ReorderByFallbackCount(rows, tokens)
	}
}
