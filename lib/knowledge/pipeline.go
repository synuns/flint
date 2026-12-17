package knowledge

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/synuns/flint/lib/store"
)

type PipelineCase struct {
	ID         string
	Name       string
	Signal     string
	Source     string
	Tag        string
	Confidence string
	Since      string
}

var pipelineCases = []PipelineCase{
	{
		ID:         "correction-b",
		Name:       "교정 B안(에이전트 계약)",
		Signal:     "사용자 교정을 에이전트가 인지해 즉시 적립(스킬 지침)",
		Source:     "correction",
		Tag:        "correction",
		Confidence: "0.7",
		Since:      "v1.11.0",
	},
	{
		ID:         "correction-a",
		Name:       "교정 A안(훅 감지)",
		Signal:     "UserPromptSubmit 훅 — 로컬 필터가 교정 마커 매칭",
		Source:     "correction",
		Tag:        "correction",
		Confidence: "0.4",
		Since:      "v1.14.0",
	},
	{
		ID:         "gap",
		Name:       "회상 실패·반복",
		Signal:     "owned_miss 당일 누적이 gap_query_threshold 도달",
		Source:     "gap",
		Tag:        "gap-candidate",
		Confidence: "0.4",
		Since:      "v1.12.0",
	},
	{
		ID:         "mcp",
		Name:       "MCP 도구 호출",
		Signal:     "flint MCP 서버 경로 관측",
		Source:     "mcp",
		Tag:        "",
		Confidence: "관측",
		Since:      "v0.2.6",
	},
	{
		ID:         "session-distill",
		Name:       "세션 증류",
		Signal:     "PostCompact 훅 — 압축 요약의 세션 행 적립",
		Source:     "hook",
		Tag:        "",
		Confidence: "0.5",
		Since:      "v0.27",
	},
	{
		ID:         "manual",
		Name:       "수동",
		Signal:     "사람 명시 적립(confidence·태그 지정)",
		Source:     "manual",
		Tag:        "",
		Confidence: "지정",
		Since:      "v0.1",
	},
	{
		ID:         "survived",
		Name:       "검증된 성공",
		Signal:     "동일 (knowledge_id, session) 재회상 관측",
		Source:     "",
		Tag:        "",
		Confidence: "관측",
		Since:      "v1.14.0",
	},
	{
		ID:         "echo",
		Name:       "에코 검토",
		Signal:     "write 응답 echo 필드 — 근접 활성 행 duplicates/contradicts 보고",
		Source:     "",
		Tag:        "",
		Confidence: "관측",
		Since:      "v1.17.0",
	},
	{
		ID:         "vault-digest",
		Name:       "볼트 문서 소화",
		Signal:     "에이전트 계약 — vault 원본 접촉 후 claim 단위 요약 적립(원문 복사 금지)",
		Source:     "vault_digest",
		Tag:        "",
		Confidence: vaultDigestConfidence(),
		Since:      "v1.47.0",
	},
	{
		ID:         "pattern",
		Name:       "반복 과업 절차 후보",
		Signal:     "동일 state_hash 인스턴스가 task_repeat_min 최초 교차 — 절차 stub 자동 적립",
		Source:     "pattern",
		Tag:        "pattern",
		Confidence: patternConfidence(),
		Since:      "v1.51.0",
	},
	{
		ID:         "curation",
		Name:       "캡처 정책 메타 후보",
		Signal:     "recall-audit 무용 (source×claim) 클러스터가 curation_cluster_min 최초 교차",
		Source:     "curation",
		Tag:        "curation",
		Confidence: curationConfidence(),
		Since:      "v1.52.0",
	},
}

func PipelineCases() []PipelineCase {
	out := make([]PipelineCase, len(pipelineCases))
	copy(out, pipelineCases)
	for i := range out {
		if out[i].ID == "vault-digest" {
			out[i].Confidence = vaultDigestConfidence()
		}
	}
	return out
}

func vaultDigestConfidence() string {
	m, ok := store.ThresholdMetaByKey("vault_digest_confidence")
	f, isFloat := m.Default.(float64)
	if !ok || !isFloat {
		return "0.6"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func patternConfidence() string {
	m, ok := store.ThresholdMetaByKey("pattern_confidence")
	f, isFloat := m.Default.(float64)
	if !ok || !isFloat {
		return "0.6"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func curationConfidence() string {
	m, ok := store.ThresholdMetaByKey("curation_confidence")
	f, isFloat := m.Default.(float64)
	if !ok || !isFloat {
		return "0.6"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

const matrixDash = "—"

func PipelineCaseMatrix() string {
	var b strings.Builder
	b.WriteString("| 케이스 | 입구 신호 | source | 태그 | confidence | 구현 |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, c := range pipelineCases {
		source, tag := c.Source, c.Tag
		if source == "" {
			source = matrixDash
		}
		if tag == "" {
			tag = matrixDash
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			c.Name, c.Signal, source, tag, c.Confidence, c.Since)
	}
	return b.String()
}
