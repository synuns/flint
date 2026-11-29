package knowledge

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/wire"
)

func hotMetaRows() [][]any {
	ts := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	recent := time.Now().UTC().Add(-time.Hour)
	return [][]any{
		{"decision", "골든토픽B", "요약B 정리", ts.Add(-time.Minute), int32(11), ts, ts, int32(2), recent, ":adr:"},
		{"decision", "골든토픽A", "요약A 확정", ts, int32(7), ts, ts, int32(9), recent, ":adr:"},
	}
}

func hotMetaHeadlineRows() [][]any {
	ts := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	recent := time.Now().UTC().Add(-time.Hour)
	return [][]any{
		{"decision", "골든토픽B", "요약B 정리", ts.Add(-time.Minute), int32(11), int32(2), recent, ":adr:"},
		{"decision", "골든토픽A", "요약A 확정", ts, int32(7), int32(9), recent, ":adr:"},
	}
}

func hotMetaStore(t *testing.T, rows [][]any, meta map[string]string, metaQueries *int, metaErr error) *fakeStore {
	t.Helper()
	return &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "FROM hot_view"):
			return rows, nil
		case strings.Contains(sql, "FROM meta"):
			if metaQueries != nil {
				*metaQueries++
			}
			if metaErr != nil {
				return nil, metaErr
			}
			if strings.Contains(sql, "SELECT key, value") {
				var rows [][]any
				for k, v := range meta {
					rows = append(rows, []any{k, v})
				}
				return rows, nil
			}
			if len(args) == 1 {
				if k, ok := args[0].(string); ok {
					if v, has := meta[k]; has {
						return [][]any{{v}}, nil
					}
				}
			}
			return nil, nil
		}
		return nil, nil
	}}
}

func TestHotMetaRoundtripsPerKey(t *testing.T) {
	injectHotSeams(t)
	metaQ := 0
	f := hotMetaStore(t, hotMetaHeadlineRows(), map[string]string{"hot_budget": "1500"}, &metaQ, nil)
	var out bytes.Buffer
	if code := RunHot(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunHot exit = %d: %s", code, out.String())
	}
	if metaQ != 2 {
		t.Errorf("meta 읽기 왕복 %d회, want 2(thresholds 일괄 1 + hot_budget 파라미터화 1 — ExposureProfileFn은 seam 주입으로 무조회)", metaQ)
	}
}

func TestHotMetaErrorKeepsDefaults(t *testing.T) {
	injectHotSeams(t)
	metaQ := 0
	f := hotMetaStore(t, hotMetaHeadlineRows(), nil, &metaQ, errors.New("meta down"))
	var out bytes.Buffer
	if code := RunHot(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("meta 조회 실패 시 exit = %d, want 0(기본값 승계): %s", code, out.String())
	}
	if !strings.Contains(out.String(), "[flint] active 0 · pending 0 · recent decisions: 골든토픽A") {
		t.Errorf("기본값 경로 헤드라인 변형: %q", out.String())
	}
}

func TestHotHeadlineGoldenBytes(t *testing.T) {
	injectHotSeams(t)
	f := hotMetaStore(t, hotMetaHeadlineRows(), map[string]string{"hot_budget": "1500"}, nil, nil)
	var out bytes.Buffer
	if code := RunHot(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunHot exit = %d: %s", code, out.String())
	}
	want := "[flint] active 0 · pending 0 · recent decisions: 골든토픽A · 골든토픽B — recall: flint read <query>\n"
	if out.String() != want {
		t.Errorf("헤드라인 골든 불일치:\ngot  %q\nwant %q", out.String(), want)
	}
}

func TestHotHeadlineGoldenMinimalProfile(t *testing.T) {
	injectHotSeams(t)
	saved := ExposureProfileFn
	ExposureProfileFn = func(getKV func(string) (string, error)) string { return wire.ExposureProfile(getKV) }
	t.Cleanup(func() { ExposureProfileFn = saved })
	f := hotMetaStore(t, hotMetaHeadlineRows(), map[string]string{"exposure_profile": "minimal"}, nil, nil)
	var out bytes.Buffer
	if code := RunHot(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunHot exit = %d: %s", code, out.String())
	}
	want := "[flint] active 0 · pending 0\n"
	if out.String() != want {
		t.Errorf("minimal 헤드라인 골든 불일치:\ngot  %q\nwant %q", out.String(), want)
	}
}

func TestHotFullGoldenBytes(t *testing.T) {
	injectHotSeams(t)
	f := hotMetaStore(t, hotMetaRows(), map[string]string{"hot_budget": "1500"}, nil, nil)
	var out bytes.Buffer
	if code := RunHot(context.Background(), f, []string{"--full"}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunHot --full exit = %d: %s", code, out.String())
	}
	want := "decision|골든토픽A|요약A 확정|2026-11-20 12:00:00 +0000 UTC\ndecision|골든토픽B|요약B 정리|2026-11-20 11:59:00 +0000 UTC\n"
	if out.String() != want {
		t.Errorf("full 골든 불일치:\ngot  %q\nwant %q", out.String(), want)
	}
}

func TestHotMetaThresholdsOverrideViaBatch(t *testing.T) {
	injectHotSeams(t)
	ts := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	recent := time.Now().UTC().Add(-time.Hour)
	rows := [][]any{
		{"decision", "저점", "요약", ts, int32(2), ts, ts, int32(7), recent, ":adr:"},
		{"decision", "완만감쇠", "요약", ts, int32(1), ts, ts, int32(10), recent.Add(-96 * time.Hour), ":adr:"},
	}
	f := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		switch {
		case strings.Contains(sql, "FROM hot_view"):
			return rows, nil
		case strings.Contains(sql, "FROM meta"):
			return [][]any{{"decay_rate", "0.5"}}, nil
		}
		return nil, nil
	}}
	var out bytes.Buffer
	if code := RunHot(context.Background(), f, []string{"--full"}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunHot --full exit = %d: %s", code, out.String())
	}
	idxSlow := strings.Index(out.String(), "완만감쇠")
	idxLow := strings.Index(out.String(), "저점")
	if idxSlow < 0 || idxLow < 0 || idxSlow > idxLow {
		t.Errorf("순서 = 완만감쇠@%d 저점@%d, want 완만감쇠 선행(배치 전달 0.5 계수: 8 > 7): %q", idxSlow, idxLow, out.String())
	}
}
