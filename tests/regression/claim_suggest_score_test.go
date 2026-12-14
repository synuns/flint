package regression

import (
	"testing"

	"github.com/synuns/flint/lib/knowledge"
)

type claimCorpusItem struct {
	topic   string
	summary string
	want    string
}

var claimSuggestCorpus = []claimCorpusItem{
	{"엔진 분리 방향 합의", "두 안 중 백엔드 분리로 합의함", "decision"},
	{"스토리지 정책 확정", "임계값 정책을 확정했다", "decision"},
	{"새 인코딩 도입", "JSONL 인코딩을 도입했다", "decision"},
	{"라이선스 정책 채택", "MIT 라이선스를 채택", "decision"},
	{"배포 주기 결정", "주간 배포로 결정", "decision"},
	{"schema contract adopted", "the schema contract is adopted", "decision"},
	{"계약 테스트 기준", "계약 문서 갱신", "decision"},
	{"decide on retry policy", "we decide exponential backoff", "decision"},
	{"마케팅 채널 합의", "채널 운영 안 합의", "decision"},
	{"single source contract", "view contract stays", "decision"},
	{"엔진 기동 절차", "3단계로 기동한다", "procedure"},
	{"백업 경로 점검", "지정 경로를 순회 점검", "procedure"},
	{"복구 방법 정리", "스냅샷 복원 방법", "procedure"},
	{"deploy steps", "follow the steps in order", "procedure"},
	{"runbook 갱신", "운영 runbook 절차 반영", "procedure"},
	{"알림 회로 정비", "알림 전달 회로 점검", "procedure"},
	{"upgrade procedure", "documented procedure for upgrades", "procedure"},
	{"롤백 경로", "장애 시 롤백 경로 확보", "procedure"},
	{"검수 단계 추가", "발행 전 검수 단계", "procedure"},
	{"온보딩 절차", "신규 기여자 온보딩 절차", "procedure"},
	{"incident postmortem", "재발 방지 대책 정리", "lesson"},
	{"OOM 사고 기록", "메모리 사고 재발 회피", "lesson"},
	{"flake in CI", "the flake returned", "lesson"},
	{"마이그레이션 실패", "실패 원인 교훈", "lesson"},
	{"regression caught late", "the regression slipped through", "lesson"},
	{"드리프트 재발", "재발 방지 회피책", "lesson"},
	{"lesson learned", "the lesson is explicit", "lesson"},
	{"오탐 주의", "bounds 해석 주의", "lesson"},
	{"스크립트 깨짐", "파서가 깨진 사례", "lesson"},
	{"회피 전략", "전체 삭제 대신 격리로 회피", "lesson"},
	{"주간 회고", "내용 없음", ""},
	{"memo", "notes only", ""},
	{"일지", "", ""},
}

const claimSuggestBaselineAccuracy = 1.0

func TestClaimSuggestBaseline(t *testing.T) {
	correct := 0
	for _, item := range claimSuggestCorpus {
		if got := knowledge.SuggestClaim(item.topic, item.summary); got == item.want {
			correct++
		} else {
			t.Errorf("SuggestClaim(%q,%q)=%q, want %q", item.topic, item.summary, got, item.want)
		}
	}
	accuracy := float64(correct) / float64(len(claimSuggestCorpus))
	if accuracy < claimSuggestBaselineAccuracy {
		t.Errorf("코퍼스 정확도 %.3f, 기준선 하한 %.3f 미달", accuracy, claimSuggestBaselineAccuracy)
	}
}
