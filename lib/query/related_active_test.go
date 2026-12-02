package query

import (
	"os"
	"strings"
	"testing"
)

func TestRelatedExcludesPending(t *testing.T) {
	sql, _ := BuildRelatedRead(7)
	forward := "WHERE l.from_id = $1 AND k.status = 'active'"
	reverse := "WHERE l.to_id = $1 AND k.status = 'active'"
	if !strings.Contains(sql, forward) {
		t.Errorf("forward 가지 pending 제외 필터 부재: %s", sql)
	}
	if !strings.Contains(sql, reverse) {
		t.Errorf("reverse 가지 pending 제외 필터 부재: %s", sql)
	}
}

func TestRelatedActiveShown(t *testing.T) {
	sql, _ := BuildRelatedRead(7)
	for _, frag := range []string{
		"FROM knowledge_links",
		"l.from_id = $1",
		"l.to_id = $1",
		"k.id = l.to_id::int",
		"k.id = l.from_id::int",
		"'forward'",
		"'reverse'",
		"UNION ALL",
		"ORDER BY id",
		"LIMIT 5",
	} {
		if !strings.Contains(sql, frag) {
			t.Errorf("active 링크 표시 조각 %q 누락: %s", frag, sql)
		}
	}
}

func TestViewUnchanged(t *testing.T) {
	b, err := os.ReadFile("../sqlfs/views.sql")
	if err != nil {
		t.Fatalf("views.sql 읽기: %v", err)
	}
	s := string(b)
	if !strings.Contains(s, "WHERE invalid_at IS NULL") {
		t.Error("active_knowledge 뷰의 invalid_at 한정 조건이 사라짐 — 뷰 수정 금지 위반")
	}
	if strings.Contains(s, "active_knowledge AS\nSELECT id, topic, summary, tags, entity, domain, confidence, origin,\n       status, content_hash, session_id, valid_at, ingested_at,\n       read_count, last_read_at\nFROM knowledge\nWHERE invalid_at IS NULL AND status") {
		t.Error("active_knowledge 뷰에 status 필터 추가됨 — 쿼리 측 필터 위반")
	}
}
