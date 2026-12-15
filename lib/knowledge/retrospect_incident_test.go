package knowledge

import (
	"strings"
	"testing"
)

func TestParseIncidentMultilineRecord(t *testing.T) {
	data := []byte(`{"kind": "rule-block", "agent": "T1", "context": "물리줄 첫째
물리줄 둘째
물리줄 셋째"}
{"kind": "probe", "agent": "T9", "context": "한 줄 레코드"}
`)
	items := ParseIncidentLines(data)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	it := items[0]
	if it.Source != "incident" {
		t.Errorf("Source = %q, want incident", it.Source)
	}
	if it.Kind != "rule-block" {
		t.Errorf("Kind = %q, want rule-block", it.Kind)
	}
	if it.Claim != "lesson" {
		t.Errorf("Claim = %q, want lesson", it.Claim)
	}
	if it.Ref != "incident:L1" {
		t.Errorf("Ref = %q, want incident:L1", it.Ref)
	}
	if it.Topic != "incident rule-block T1" {
		t.Errorf("Topic = %q, want incident rule-block T1", it.Topic)
	}
	if !strings.Contains(it.Summary, "물리줄 첫째") {
		t.Errorf("Summary = %q, want 첫째 포함", it.Summary)
	}
}

func TestParseIncidentSkipsOtherKinds(t *testing.T) {
	data := []byte(`{"kind": "test-failure", "agent": "T3", "context": "실패"}
{"kind": "exception", "agent": "T2", "context": "예외"}
{"kind": "rule-rewrite", "agent": "T6", "context": "교정 재작성"}
`)
	items := ParseIncidentLines(data)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].Kind != "rule-rewrite" {
		t.Errorf("Kind = %q, want rule-rewrite", items[0].Kind)
	}
	if items[0].Ref != "incident:L3" {
		t.Errorf("Ref = %q, want incident:L3", items[0].Ref)
	}
}

func TestParseIncidentTruncatedTail(t *testing.T) {
	onlyTail := []byte("{\"kind\": \"rule-block\", \"agent\": \"T1\", \"context\": \"잘린 꼬리")
	if items := ParseIncidentLines(onlyTail); len(items) != 0 {
		t.Fatalf("items = %d, want 0", len(items))
	}
	data := []byte(`{"kind": "rule-block", "agent": "T1", "context": "완전 레코드"}
{"kind": "rule-rewrite", "agent": "T6", "context": "잘린 꼬리`)
	items := ParseIncidentLines(data)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].Ref != "incident:L1" {
		t.Errorf("Ref = %q, want incident:L1", items[0].Ref)
	}
}

func TestParseIncidentBufferReset(t *testing.T) {
	data := []byte(`{"kind": "rule-block", "agent": "T1", "context": "첫 레코드"}
{"kind": "rule-block", "agent": "T2", "context": "둘째 레코드"}
`)
	items := ParseIncidentLines(data)
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	if items[0].Ref != "incident:L1" || items[1].Ref != "incident:L2" {
		t.Errorf("Refs = %q,%q want L1,L2", items[0].Ref, items[1].Ref)
	}

	oversized := "{\"kind\": \"rule-block\", \"agent\": \"T1\", \"context\": \"" +
		strings.Repeat("가", 70*1024) + "\"}\n" +
		"{\"kind\": \"rule-block\", \"agent\": \"T2\", \"context\": \"상한 후 레코드\"}\n"
	items = ParseIncidentLines([]byte(oversized))
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].Ref != "incident:L2" {
		t.Errorf("Ref = %q, want incident:L2", items[0].Ref)
	}
}

func TestParseIncidentSummaryRunesAndAliases(t *testing.T) {
	long := strings.Repeat("나", 120)
	data := []byte("{\"kind\": \"rule-block\", \"tool\": \"Bash\", \"command\": \"" + long + "\"}\n")
	items := ParseIncidentLines(data)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if got := len([]rune(items[0].Summary)); got != 80 {
		t.Errorf("Summary runes = %d, want 80", got)
	}
	if items[0].Topic != "incident rule-block Bash" {
		t.Errorf("Topic = %q, want incident rule-block Bash", items[0].Topic)
	}
}
