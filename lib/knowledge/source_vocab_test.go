package knowledge

import (
	"bytes"
	"context"
	"os"
	"slices"
	"strings"
	"testing"
)

func seamRealStatus() bool {
	return os.Getenv("SUPERLITE_REAL") == "1"
}

var fakeStatusVocab = []string{"pending", "active", "invalidated"}

func fakeIsValidStatus(s string) bool {
	return slices.Contains(fakeStatusVocab, s)
}

func installStatusSeam(t *testing.T) {
	t.Helper()
	if seamRealStatus() {
		return
	}
	oldValid, oldVocab := isValidStatusFn, statusVocabularyFn
	isValidStatusFn = fakeIsValidStatus
	statusVocabularyFn = func() []string { return slices.Clone(fakeStatusVocab) }
	t.Cleanup(func() { isValidStatusFn, statusVocabularyFn = oldValid, oldVocab })
}

func TestSourceErrorTextDerived(t *testing.T) {
	derived := strings.Join(ReadChannelVocabulary(), "|")
	if derived != "hook|cli|mcp" {
		t.Fatalf("ReadChannelVocabulary 파생 문구 = %q", derived)
	}
	var out bytes.Buffer
	if code := RunRead(context.Background(), &fakeStore{},
		[]string{"--source", "bogus", "q"}, strings.NewReader(""), &out); code != 3 {
		t.Fatalf("exit = %d, want 3: %s", code, out.String())
	}
	if !strings.Contains(out.String(), derived) {
		t.Fatalf("오류 문구가 등록표 파생이 아님: %s", out.String())
	}
	for _, ch := range ReadChannelVocabulary() {
		if !readChannelValid(ch) {
			t.Fatalf("읽기 채널 %q 거부됨", ch)
		}
	}
	if readChannelValid("bogus") {
		t.Fatal("bogus 채널 통과")
	}
	writeDerived := strings.Join(SourceVocabulary(), "|")
	if !strings.Contains(ErrInvalidSource.Error(), writeDerived) {
		t.Fatalf("ErrInvalidSource가 등록표 파생이 아님: %v", ErrInvalidSource)
	}
	originDerived := strings.Join(OriginVocabulary(), "|")
	if originDerived != "agent|human" {
		t.Fatalf("OriginVocabulary 파생 문구 = %q", originDerived)
	}
	out.Reset()
	if code := RunRead(context.Background(), &fakeStore{},
		[]string{"--origin", "bogus", "q"}, strings.NewReader(""), &out); code != 3 {
		t.Fatalf("origin exit = %d, want 3: %s", code, out.String())
	}
	if !strings.Contains(out.String(), originDerived) {
		t.Fatalf("origin 오류 문구가 등록표 파생이 아님: %s", out.String())
	}
}

func TestDefaultSourceConst(t *testing.T) {
	if DefaultSource() != "manual" {
		t.Fatalf("DefaultSource = %q, want manual", DefaultSource())
	}
	if !slices.Contains(SourceVocabulary(), DefaultSource()) {
		t.Fatal("DefaultSource가 SourceVocabulary 밖")
	}
	src, err := ParseSourceFlag(nil)
	if err != nil || src != DefaultSource() {
		t.Fatalf("플래그 부재 기본 = (%q, %v), want (%q, nil)", src, err, DefaultSource())
	}
	if !slices.Contains(SourceVocabulary(), sourceHook) {
		t.Fatal("sourceHook이 SourceVocabulary 밖")
	}
	if !slices.Contains(ReadChannelVocabulary(), sourceHook) {
		t.Fatal("sourceHook이 ReadChannelVocabulary 밖")
	}
	hookSrc, err := ParseSourceFlag([]string{"--source", sourceHook})
	if err != nil || hookSrc != sourceHook {
		t.Fatalf("hook source = (%q, %v)", hookSrc, err)
	}
}

func TestPipelineMatrixIterates(t *testing.T) {
	want := []string{"hook", "manual", "mcp", "correction", "gap", "vault_digest", "pattern", "curation"}
	got := SourceVocabulary()
	if !slices.Equal(got, want) {
		t.Fatalf("SourceVocabulary = %v, want %v", got, want)
	}
	got[0] = "mutated"
	if !slices.Equal(SourceVocabulary(), want) {
		t.Fatal("SourceVocabulary가 내부 등록표 미복사")
	}
	cases := PipelineCases()
	for _, c := range cases {
		if c.Source == "" {
			continue
		}
		if !slices.Contains(want, c.Source) {
			t.Fatalf("파이프라인 케이스 %q source %q 미등록", c.ID, c.Source)
		}
	}
	cases[0].Name = "mutated-name"
	matrix := PipelineCaseMatrix()
	if strings.Contains(matrix, "mutated-name") {
		t.Fatal("PipelineCaseMatrix가 내부 등록표 미복사")
	}
	for _, c := range PipelineCases() {
		if !strings.Contains(matrix, c.Name) {
			t.Fatalf("매트릭스에 케이스 %q 누락", c.Name)
		}
		expect := c.Source
		if expect == "" {
			expect = matrixDash
		}
		if !strings.Contains(matrix, expect) {
			t.Fatalf("매트릭스에 source %q 누락", expect)
		}
	}
}

func TestReadStatusValidated(t *testing.T) {
	installStatusSeam(t)
	expected := strings.Join(statusVocabularyFn(), "|")
	var out bytes.Buffer
	if code := RunRead(context.Background(), &fakeStore{},
		[]string{"--status", "bogus", "q"}, strings.NewReader(""), &out); code != 3 {
		t.Fatalf("exit = %d, want 3: %s", code, out.String())
	}
	if !strings.Contains(out.String(), expected) {
		t.Fatalf("오류 문구가 상태 등록표 파생이 아님: %s", out.String())
	}
	st := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM knowledge") {
			return hitRowsFixture, nil
		}
		return nil, nil
	}}
	out.Reset()
	if code := RunRead(context.Background(), st,
		[]string{"--status", "active", "백업"}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("유효 status exit = %d, want 0: %s", code, out.String())
	}
	oldValid := isValidStatusFn
	isValidStatusFn = func(string) bool { return false }
	t.Cleanup(func() { isValidStatusFn = oldValid })
	out.Reset()
	if code := RunRead(context.Background(), st,
		[]string{"--status", "active", "백업"}, strings.NewReader(""), &out); code != 3 {
		t.Fatalf("IsValidStatus 경유 아님(항상 거부 시 exit = %d, want 3)", code)
	}
}
