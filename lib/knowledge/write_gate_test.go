package knowledge

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestWriteFloorTopicBoundary(t *testing.T) {
	ok := &fakeStore{}
	out, code := run(t, ok, []string{"knowledge"},
		`{"topic":"가나","summary":"합성 데모 요약","confidence":0.9}`+"\n")
	if code != 0 || !strings.Contains(out, `"status":"committed"`) {
		t.Fatalf("2루닌 토픽 exit=%d out=%s, want 0/committed", code, out)
	}
	f := &fakeStore{}
	out, code = run(t, f, []string{"knowledge"},
		`{"topic":"가","summary":"합성 데모 요약","confidence":0.9}`+"\n")
	if code != 3 {
		t.Fatalf("1루닌 토픽 exit=%d, want 3; out=%s", code, out)
	}
	if !strings.Contains(out, `"error":"schema"`) || !strings.Contains(out, `"field":"topic"`) {
		t.Fatalf("토픽 하한 오류 모양 미충족: %s", out)
	}
	if len(f.inserted) != 0 {
		t.Fatalf("하한 위반 적립 발생: %d건", len(f.inserted))
	}
}

func TestWriteFloorSummaryBoundary(t *testing.T) {
	ok := &fakeStore{}
	out, code := run(t, ok, []string{"knowledge"},
		`{"topic":"데모 토픽","summary":"일이삼사오육칠팔","confidence":0.9}`+"\n")
	if code != 0 || !strings.Contains(out, `"status":"committed"`) {
		t.Fatalf("8루닌 요약 exit=%d out=%s, want 0/committed", code, out)
	}
	f := &fakeStore{}
	out, code = run(t, f, []string{"knowledge"},
		`{"topic":"데모 토픽","summary":"일이삼사오육칠","confidence":0.9}`+"\n")
	if code != 3 {
		t.Fatalf("7루닌 요약 exit=%d, want 3; out=%s", code, out)
	}
	if !strings.Contains(out, `"error":"schema"`) || !strings.Contains(out, `"field":"summary"`) {
		t.Fatalf("요약 하한 오류 모양 미충족: %s", out)
	}
	if len(f.inserted) != 0 {
		t.Fatalf("하한 위반 적립 발생: %d건", len(f.inserted))
	}
}

func TestWriteFloorCountsRunesNotBytes(t *testing.T) {
	if got := utf8.RuneCountInString("한글"); got != 2 {
		t.Fatalf("루닌 전제 실패: %d", got)
	}
	f := &fakeStore{}
	out, code := run(t, f, []string{"knowledge"},
		`{"topic":"한글","summary":"합성 데모 요약","confidence":0.9}`+"\n")
	if code != 0 || !strings.Contains(out, `"status":"committed"`) {
		t.Fatalf("2루닌(6바이트) 토픽 exit=%d out=%s, want 0/committed", code, out)
	}
}

func TestWriteFloorBatchRejectsWholeBatch(t *testing.T) {
	f := &fakeStore{}
	jsonl := `{"topic":"데모 정상","summary":"합성 데모 요약","confidence":0.9}` + "\n" +
		`{"topic":"가","summary":"합성 데모 요약","confidence":0.9}` + "\n"
	out, code := run(t, f, []string{"knowledge"}, jsonl)
	if code != 3 {
		t.Fatalf("배치 일부 위반 exit=%d, want 3; out=%s", code, out)
	}
	if !strings.Contains(out, `"field":"topic"`) {
		t.Fatalf("배치 거부 오류 미포함: %s", out)
	}
	if len(f.inserted) != 0 || len(f.commits) != 0 {
		t.Fatalf("배치 전체 거부 위반: 삽입 %d·커밋 %d", len(f.inserted), len(f.commits))
	}
}

func TestWriteFloorMetaOverride(t *testing.T) {
	f := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM meta WHERE key IN") {
			return [][]any{{"write_min_summary_runes", "50"}}, nil
		}
		return nil, nil
	}}
	out, code := run(t, f, []string{"knowledge"},
		`{"topic":"데모 토픽","summary":"일이삼사오육칠팔","confidence":0.9}`+"\n")
	if code != 3 {
		t.Fatalf("메타 오버라이드(50) 8루닌 요약 exit=%d, want 3; out=%s", code, out)
	}
	if !strings.Contains(out, `"field":"summary"`) {
		t.Fatalf("오버라이드 요약 필드 오류 미포함: %s", out)
	}
	if len(f.inserted) != 0 {
		t.Fatalf("오버라이드 거부 후 적립 발생: %d건", len(f.inserted))
	}
}
