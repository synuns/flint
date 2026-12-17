package knowledge

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/store"
)

func TestRecurrenceBumpsCuration(t *testing.T) {
	cap := &counterCaptureV{}
	lessonRows := [][]any{
		{int64(31), "retrospect:git:demo-a", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			"fix demo parser and add regression test", "합성 데모 재발 교훈"},
		{int64(32), "retrospect:git:demo-b", time.Now().UTC(),
			"무관 최근 토픽", "합성 데모"},
		{int64(33), "retrospect:git:demo-c", time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
			"무관 오래 토픽", "합성 데모"},
	}
	logStr := "abc123def456abc123def456abc12" + "\x1f" + "2026-12-10" + "\x1f" +
		"fix demo parser and add regression test" + "\x1f" + "합성 데모 본문"
	prev := retrospectGitLogDir
	retrospectGitLogDir = func(ctx context.Context, dir string) (string, error) {
		return logStr, nil
	}
	t.Cleanup(func() { retrospectGitLogDir = prev })

	f := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		cap.queries = append(cap.queries, capturedQueryV{sql, args})
		if strings.Contains(sql, "claim = 'lesson'") {
			return lessonRows, nil
		}
		return nil, nil
	}}
	var out bytes.Buffer
	code := runRecurrence(context.Background(), f, []string{"demo"},
		store.DefaultThresholds(), &out)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (out: %s)", code, out.String())
	}
	if got := cap.sum("daily:recurrence_recurred:"); got != 1 {
		t.Errorf("recurrence_recurred 범프 = %d, want 1(재발 교훈 1건)", got)
	}
	if !strings.Contains(out.String(), `"verdict":"recurred"`) {
		t.Errorf("출력에 recurred verdict 없음: %s", out.String())
	}
	if !strings.Contains(out.String(), `"status":"recurrence","lessons":3`) {
		t.Errorf("요약 라인 스키마 불변 위반: %s", out.String())
	}
	for _, unwanted := range []string{`"verdict":"blocked"`, `"verdict":"insufficient"`} {
		if !strings.Contains(out.String(), unwanted) {
			t.Errorf("출력에 %s 필요(스키마 보존): %s", unwanted, out.String())
		}
	}
}
