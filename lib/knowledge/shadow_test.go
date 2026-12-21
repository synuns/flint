package knowledge

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/store"
)

func shadowTH() store.Thresholds {
	return store.Thresholds{PendingAgeDays: 7, PendingPromoteDays: 3, PendingPromoteMinRunes: 40}
}

func shadowQueryFn(rows [][]any) func(string, []any) ([][]any, error) {
	return func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "status = 'pending'") {
			return rows, nil
		}
		return nil, nil
	}
}

func TestShadowPromoteBoundary(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	body := strings.Repeat("합", 40)
	short := strings.Repeat("합", 39)
	rows := [][]any{
		{int32(301), "경계 정확 3일(합성 데모)", body, "agent", now.Add(-72 * time.Hour)},
		{int32(302), "경계 3일 초과(합성 데모)", body, "agent", now.Add(-73 * time.Hour)},
		{int32(303), "경계 본문 부족(합성 데모)", short, "agent", now.Add(-72 * time.Hour)},
	}
	st := &fakeStore{queryFn: shadowQueryFn(rows)}
	rep, err := ShadowPromote(context.Background(), st, shadowTH(), now)
	if err != nil {
		t.Fatalf("ShadowPromote: %v", err)
	}
	if rep.WouldPromote != 1 || len(rep.IDs) != 1 || rep.IDs[0] != 301 {
		t.Errorf("3일 경계+본문 40룬 행 미승격: %+v", rep)
	}
	if rep.Hold != 2 {
		t.Errorf("경계 밖 행 hold=%d, want 2: %+v", rep.Hold, rep)
	}
}

func TestShadowPromoteExcludesPreference(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	body := strings.Repeat("합", 40)
	rows := [][]any{
		{int32(401), "선호 경계 승격 행(합성 데모)", body, "agent", now.Add(-72 * time.Hour), "preference"},
		{int32(402), "일반 경계 승격 행(합성 데모)", body, "agent", now.Add(-72 * time.Hour), "main"},
		{int32(403), "선호 보류 행(합성 데모)", "짧다", "agent", now.Add(-24 * time.Hour), "preference"},
	}
	st := &fakeStore{queryFn: shadowQueryFn(rows)}
	rep, err := ShadowPromote(context.Background(), st, shadowTH(), now)
	if err != nil {
		t.Fatalf("ShadowPromote: %v", err)
	}
	if rep.WouldPromote != 1 || len(rep.IDs) != 1 || rep.IDs[0] != 402 {
		t.Errorf("preference 제외 후 would-promote 불일치: %+v IDs=%v", rep, rep.IDs)
	}
	if rep.ExcludedPreference != 1 {
		t.Errorf("ExcludedPreference=%d, want 1: %+v", rep.ExcludedPreference, rep)
	}
	if rep.Hold != 1 {
		t.Errorf("비승격 선호 행 hold=%d, want 1: %+v", rep.Hold, rep)
	}
}

func TestShadowPromoteCounts(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	rows := [][]any{
		{int32(101), "쉐도우 최근 승격 행(합성 데모)", strings.Repeat("합", 45), "agent", now.Add(-24 * time.Hour)},
		{int32(102), "쉐도우 차일 승격 행(합성 데모)", strings.Repeat("합", 44), "agent", now.Add(-48 * time.Hour)},
		{int32(103), "쉐도우 노후 만료 행(합성 데모)", strings.Repeat("합", 50), "agent", now.Add(-216 * time.Hour)},
		{int32(104), "쉐도우 짧은 보류 행(합성 데모)", "짧다", "agent", now.Add(-24 * time.Hour)},
		{int32(105), "쉐도우 병합 근사 행(합성 데모)", strings.Repeat("합", 42), "agent", now.Add(-24 * time.Hour)},
	}
	st := &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "status = 'active'") {
			return [][]any{{int32(7), "쉐도우 병합 근사 행(합성 데모) 기존"}}, nil
		}
		return shadowQueryFn(rows)(sql, args)
	}}
	rep, err := ShadowPromote(context.Background(), st, shadowTH(), now)
	if err != nil {
		t.Fatalf("ShadowPromote: %v", err)
	}
	if rep.WouldPromote != 2 || rep.Expire != 1 || rep.Merge != 1 || rep.Hold != 1 {
		t.Errorf("집계 불일치: %+v", rep)
	}
	if len(rep.IDs) != 2 || rep.IDs[0] != 101 || rep.IDs[1] != 102 {
		t.Errorf("IDs=%v, want [101 102]", rep.IDs)
	}
	if sum := rep.WouldPromote + rep.Expire + rep.Merge + rep.Hold; sum != len(rows) {
		t.Errorf("카운트 합계=%d, want %d", sum, len(rows))
	}
}

func TestPendingShadowFlagJSON(t *testing.T) {
	t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
	recent := time.Now().UTC().Add(-24 * time.Hour)
	st := &fakeStore{queryFn: shadowQueryFn([][]any{
		{int32(911), "훅 깨짐(합성 데모)", strings.Repeat("합", 40), "agent", recent},
	})}
	var out strings.Builder
	if code := RunPending(context.Background(), st, []string{"--shadow-promote"}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("exit=%d: %s", code, out.String())
	}
	want := "{\"status\":\"shadow\",\"would_promote\":1,\"expire\":0,\"merge\":0,\"hold\":0,\"excluded_preference\":0,\"ids\":\"911\"}\n"
	if out.String() != want {
		t.Errorf("출력 불일치:\n got=%s\nwant=%s", out.String(), want)
	}
	for _, q := range st.queries {
		u := strings.ToUpper(q)
		if strings.Contains(u, "INSERT INTO") || strings.Contains(u, "UPDATE ") || strings.Contains(u, "DELETE FROM") {
			t.Errorf("관측 전용 위반 — 변경 SQL 실행: %s", q)
		}
	}
}

func TestPendingOutputGoldenWithoutFlag(t *testing.T) {
	t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
	recent := time.Now().UTC().Add(-24 * time.Hour)
	st := &fakeStore{queryFn: shadowQueryFn([][]any{
		{int32(911), "훅 깨짐(합성 데모)", strings.Repeat("합", 40), "agent", recent, "lesson"},
	})}
	var out strings.Builder
	if code := RunPending(context.Background(), st, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("exit=%d: %s", code, out.String())
	}
	want := "{\"counts\":{\"expire\":0,\"hold\":0,\"merge\":0,\"pending\":1,\"promote\":1}," +
		"\"items\":[{\"id\":911,\"verdict\":\"promote\",\"age_days\":1,\"summary_runes\":40," +
		"\"origin\":\"agent\",\"topic\":\"훅 깨짐(합성 데모)\"," +
		"\"claim\":\"lesson\"," +
		"\"why\":\"recent write with sufficient body — approve --id 911 --claim lesson\"," +
		"\"next\":\"approve --id 911 --claim lesson\"}]," +
		"\"next\":\"approve --id N --claim decision|procedure|lesson [--supersede OLD] · maintain --invalidate --id N --reason ...\"," +
		"\"status\":\"ok\"}\n"
	if out.String() != want {
		t.Errorf("골든 이탈:\n got=%q\nwant=%q", out.String(), want)
	}
}

func TestSlowPendingShadowPromoteScratch(t *testing.T) {
	st := t5ScratchStore(t)
	ctx := context.Background()

	topicA := "쉐도우 승격 최근 행(합성 데모)"
	topicB := "쉐도우 만료 노후 행(합성 데모)"
	var out strings.Builder
	payload := `{"topic":%q,"summary":"합성 데모 요약 본문으로 min_runes 기준을 넘기도록 넉넉히 늘린 문장이다","confidence":0.1}` + "\n"
	if code := RunWrite(ctx, st, []string{"knowledge"},
		strings.NewReader(fmt.Sprintf(payload, topicA)+fmt.Sprintf(payload, topicB)), &out); code != 0 {
		t.Fatalf("적립 exit=%d: %s", code, out.String())
	}
	if _, err := st.pool.Exec(ctx,
		`UPDATE knowledge SET valid_at = $1 WHERE topic = $2`,
		time.Now().UTC().Add(-9*24*time.Hour), topicB); err != nil {
		t.Fatalf("노후화 실패: %v", err)
	}

	out.Reset()
	if code := RunPending(ctx, st, []string{"--shadow-promote"}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("exit=%d: %s", code, out.String())
	}
	got := out.String()
	if !strings.Contains(got, `"status":"shadow"`) || !strings.Contains(got, `"would_promote":1`) ||
		!strings.Contains(got, `"expire":1`) {
		t.Fatalf("쉐도우 리포트 불일치: %s", got)
	}

	rows, err := st.Query(ctx, `SELECT count(*) FROM knowledge WHERE status = 'pending' AND invalid_at IS NULL`)
	if err != nil {
		t.Fatalf("재조회 실패: %v", err)
	}
	if n := cellInt(t, rows[0][0]); n != 2 {
		t.Errorf("관측 후 pending=%d, want 2 — 상태 변경 금지 위반", n)
	}
}

func cellInt(t *testing.T, v any) int {
	t.Helper()
	var n int
	fmt.Sscan(fmt.Sprint(v), &n)
	return n
}
