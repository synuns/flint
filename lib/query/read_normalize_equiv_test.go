package query

import (
	"fmt"
	"strings"
	"testing"
)

func equivRows() [][]any {
	return [][]any{
		{int64(1), "rollout plan 데모 확정", "배포 단계 점검", ":demo:", "demo-team", "demo.example", "", 0.9, "", "active", int64(0)},
		{int64(2), "ｒｏｌｌｏｕｔ 계획 서술", "최적화 메모 정리", ":demo:", "demo-team", "demo.example", "", 0.7, "", "active", int64(3)},
		{int64(3), "ＲＯＬＬＯＵＴ ＰＬＡＮ 초안", "무관 회고", ":demo:", "demo-team", "demo.example", "", 0.5, "", "active", int64(0)},
		{int64(4), "회의록 기록", "최적화 회의 안건", ":demo:", "demo-team", "demo.example", "", 0.8, "", "active", int64(2)},
		{int64(5), "ㅍilｅ 정리", "배포 체크리스트", ":demo:", "demo-team", "demo.example", "", 0.6, "", "active", int64(1)},
	}
}

var equivQuery = "Ｒｏｌｌｏｕｔ ｐｌａｎ 배포 최적화 file"

func rerankRowIDs(rows [][]any) []string {
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = fmt.Sprint(row[0])
	}
	return ids
}

func TestReorderByFallbackCountEquivalence(t *testing.T) {
	resetRerankGlobals(t)
	tokens := TokenizeQuery(equivQuery)
	if len(tokens) < 4 {
		t.Fatalf("토큰 %d개, want >=4: %q", len(tokens), tokens)
	}
	rows := equivRows()
	ReorderByFallbackCount(rows, tokens)
	got := fmt.Sprint(rerankRowIDs(rows))
	want := "[2 1 5 4 3]"
	if got != want {
		t.Fatalf("재순위 순서 %s, want %s", got, want)
	}
}

func TestFallbackMatchCountRawContract(t *testing.T) {
	cases := []struct {
		tokens  []string
		topic   string
		summary string
		want    int
	}{
		{[]string{"백업", "복구"}, "flint 백업", "복구는 저장소 정지 조건에서 확인이다", 2},
		{[]string{"없는말"}, "flint 백업", "요약", 0},
		{[]string{"Ｒｏｌｌｏｕｔ", "배포"}, "rollout plan 확정", "배포 단계", 2},
		{[]string{"Ｒｏｌｌｏｕｔ"}, "rollout plan 확정", "배포 단계", 1},
		{[]string{"café"}, "café 결합", "요약", 1},
		{[]string{"filｅ"}, "file 정리", "배포", 1},
		{[]string{"①회차"}, "1회차 확인", "요약", 1},
	}
	for _, c := range cases {
		if n := fallbackMatchCount(c.tokens, c.topic, c.summary); n != c.want {
			t.Errorf("fallbackMatchCount(%q, %q, %q) = %d, want %d", c.tokens, c.topic, c.summary, n, c.want)
		}
	}
}

func TestFallbackSingleNormalizationContract(t *testing.T) {
	topic := "ᴰeploy 계획"
	norm := normalizeTokens([]string{"deploy"})
	normTopic := nfkc(strings.ToLower(topic))
	if normTopic != "Deploy 계획" {
		t.Fatalf("전제: 1회 정규화 = %q, want %q", normTopic, "Deploy 계획")
	}
	if n := fallbackMatchCountNorm(norm, normTopic, ""); n != 0 {
		t.Errorf("Norm 경로 매칭 n=%d, want 0 — 수정 문자(modifier letter) 입력은 단일 정규화 계약상 대소문자 불일치", n)
	}
	if n := fallbackMatchCount([]string{"deploy"}, topic, ""); n != 0 {
		t.Errorf("원시 래퍼 매칭 n=%d, want 0 — 래퍼·Norm 경로 단일 정규화 불일치", n)
	}
}
