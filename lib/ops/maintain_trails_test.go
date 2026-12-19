package ops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

var errReadTrailProbe = errors.New("read trail probe error")

type readTrailFake struct {
	*fakeMaintStore
	pairs    []db.ReadTrail
	pairsErr error
	minCalls []int
}

func (f *readTrailFake) ReadTrailPairs(ctx context.Context, minSessions int) ([]db.ReadTrail, error) {
	f.minCalls = append(f.minCalls, minSessions)
	if f.pairsErr != nil {
		return nil, f.pairsErr
	}
	return f.pairs, nil
}

func newReadTrailFake(t *testing.T, pairs []db.ReadTrail) *readTrailFake {
	t.Helper()
	f, _ := recallAuditFake(t, recallAuditRowsFixture())
	return &readTrailFake{fakeMaintStore: f, pairs: pairs}
}

func injectLandReadTrail(t *testing.T, calls *[]map[string]any, err error) {
	t.Helper()
	prev := landReadTrailCandidate
	landReadTrailCandidate = func(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
		*calls = append(*calls, rec)
		return 0, err
	}
	t.Cleanup(func() { landReadTrailCandidate = prev })
}

type readTrailsJSON struct {
	Status string `json:"status"`
	Min    int    `json:"min"`
	Count  int    `json:"count"`
	Pairs  *[]struct {
		A        int    `json:"a"`
		B        int    `json:"b"`
		TopicA   string `json:"topic_a"`
		TopicB   string `json:"topic_b"`
		Sessions int    `json:"sessions"`
	} `json:"pairs"`
	Summary string `json:"summary"`
}

func parseReadTrailsJSON(t *testing.T, out string) readTrailsJSON {
	t.Helper()
	var got readTrailsJSON
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &got); err != nil {
		t.Fatalf("JSON 파싱: %v — %s", err, out)
	}
	return got
}

func trailPair() db.ReadTrail {
	return db.ReadTrail{A: 41, B: 42, TopicA: "릴리스 게이트 절차", TopicB: "릴리스 서명 절차", Sessions: 3}
}

func TestMaintainReadTrails(t *testing.T) {

	t.Run("임계 충족 쌍은 응답·랜딩", func(t *testing.T) {
		f := newReadTrailFake(t, []db.ReadTrail{trailPair()})
		var calls []map[string]any
		injectLandReadTrail(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--read-trails")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		got := parseReadTrailsJSON(t, out)
		if got.Status != "read-trails" || got.Min != 3 || got.Count != 1 {
			t.Fatalf("응답 기본 필드 = %+v: %s", got, out)
		}
		if got.Pairs == nil || len(*got.Pairs) != 1 {
			t.Fatalf("pairs = %v, want 1건: %s", got.Pairs, out)
		}
		p := (*got.Pairs)[0]
		if p.A != 41 || p.B != 42 || p.TopicA != "릴리스 게이트 절차" || p.TopicB != "릴리스 서명 절차" || p.Sessions != 3 {
			t.Fatalf("pairs[0] = %+v", p)
		}
		if got.Summary == "" {
			t.Fatalf("summary 부재: %s", out)
		}
		if len(f.minCalls) != 1 || f.minCalls[0] != 3 {
			t.Fatalf("ReadTrailPairs minSessions = %v, want 폴백 3", f.minCalls)
		}
		if len(calls) != 1 {
			t.Fatalf("랜딩 = %d회, want 1", len(calls))
		}
		rec := calls[0]
		if rec["a"] != 41 || rec["b"] != 42 || rec["sessions"] != 3 {
			t.Fatalf("랜딩 rec = %v", rec)
		}
		if rec["topic_a"] != "릴리스 게이트 절차" || rec["topic_b"] != "릴리스 서명 절차" {
			t.Fatalf("랜딩 토픽 = %v", rec)
		}
	})

	t.Run("조회 결과 쌍은 세션 수 무관 전부 랜딩", func(t *testing.T) {
		f := newReadTrailFake(t, []db.ReadTrail{
			{A: 51, B: 52, TopicA: "대시보드 검증", TopicB: "대시보드 스캔", Sessions: 2},
		})
		var calls []map[string]any
		injectLandReadTrail(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--read-trails")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(calls) != 1 {
			t.Fatalf("조회 결과 쌍 랜딩 = %d회, want 1(임계 선필터는 ReadTrailPairs HAVING 계약)", len(calls))
		}
		got := parseReadTrailsJSON(t, out)
		if got.Pairs == nil || len(*got.Pairs) != 1 {
			t.Fatalf("관측 출력 유지: %s", out)
		}
	})

	t.Run("조회 실패 시 pairs 생략·exit 0", func(t *testing.T) {
		f := newReadTrailFake(t, nil)
		f.pairsErr = errReadTrailProbe
		var calls []map[string]any
		injectLandReadTrail(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--read-trails")
		if code != 0 {
			t.Fatalf("exit = %d, want 0: %s", code, out)
		}
		got := parseReadTrailsJSON(t, out)
		if got.Pairs != nil {
			t.Fatalf("pairs 필드 존재, want 생략: %s", out)
		}
		if got.Status != "read-trails" || got.Min != 3 || got.Count != 0 || got.Summary == "" {
			t.Fatalf("기존 필드 변동: %+v — %s", got, out)
		}
		if len(calls) != 0 {
			t.Fatalf("조회 실패 시 랜딩 = %d회, want 0", len(calls))
		}
	})

	t.Run("랜딩 실패 무시·출력 불변", func(t *testing.T) {
		f := newReadTrailFake(t, []db.ReadTrail{trailPair()})
		var calls []map[string]any
		injectLandReadTrail(t, &calls, errReadTrailProbe)
		out, code := runMaintainStoreArgs(t, f, "--read-trails")
		if code != 0 {
			t.Fatalf("exit = %d, want 0(랜딩 실패 무시): %s", code, out)
		}
		got := parseReadTrailsJSON(t, out)
		if got.Pairs == nil || len(*got.Pairs) != 1 {
			t.Fatalf("랜딩 실패와 무관하게 pairs 출력: %s", out)
		}
		if len(calls) != 1 {
			t.Fatalf("랜딩 시도 = %d회, want 1", len(calls))
		}
	})

	t.Run("curation_cluster_min=-1 끔은 조회 스킵", func(t *testing.T) {
		f := newReadTrailFake(t, []db.ReadTrail{trailPair()})
		orig := f.queryFn
		f.queryFn = func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "FROM meta") && strings.Contains(sql, "SELECT") {
				return [][]any{{"curation_cluster_min", "-1"}}, nil
			}
			return orig(sql, args)
		}
		var calls []map[string]any
		injectLandReadTrail(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--read-trails")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(f.minCalls) != 0 {
			t.Fatalf("끔 상태에서 ReadTrailPairs = %d회, want 0", len(f.minCalls))
		}
		if len(calls) != 0 {
			t.Fatalf("끔 상태에서 랜딩 = %d회, want 0", len(calls))
		}
		got := parseReadTrailsJSON(t, out)
		if got.Pairs != nil {
			t.Fatalf("끔 상태에서 pairs 필드 존재, want 생략: %s", out)
		}
		if got.Min != -1 {
			t.Fatalf("min = %d, want -1(끔 표시)", got.Min)
		}
	})

	t.Run("미지원 플래그는 usage exit 3", func(t *testing.T) {
		f := newReadTrailFake(t, nil)
		out, code := runMaintainStoreArgs(t, f, "--read-trails", "--unknown-flag")
		if code != 3 {
			t.Fatalf("exit = %d, want 3(usage 오류): %s", code, out)
		}
	})
}
