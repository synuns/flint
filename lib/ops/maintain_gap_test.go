package ops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/wire"
)

var errGapAuditProbe = errors.New("gap audit probe error")

type gapClusterFake struct {
	*fakeMaintStore
	clusters   []db.GapCluster
	clusterErr error
	minGroups  []int
}

func (f *gapClusterFake) GapQueryClusters(ctx context.Context, minGroup int) ([]db.GapCluster, error) {
	f.minGroups = append(f.minGroups, minGroup)
	if f.clusterErr != nil {
		return nil, f.clusterErr
	}
	return f.clusters, nil
}

func newGapClusterFake(t *testing.T, clusters []db.GapCluster) *gapClusterFake {
	t.Helper()
	f, _ := recallAuditFake(t, recallAuditRowsFixture())
	return &gapClusterFake{fakeMaintStore: f, clusters: clusters}
}

func injectLandGapCategory(t *testing.T, calls *[]map[string]any, err error) {
	t.Helper()
	prev := landGapCategoryCandidate
	landGapCategoryCandidate = func(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
		*calls = append(*calls, rec)
		return 0, err
	}
	t.Cleanup(func() { landGapCategoryCandidate = prev })
}

type gapAuditJSON struct {
	Status   string `json:"status"`
	Min      int    `json:"min"`
	Count    int    `json:"count"`
	Clusters *[]struct {
		Anchor  string   `json:"anchor"`
		Queries []string `json:"queries"`
		Count   int      `json:"count"`
	} `json:"clusters"`
	Summary string `json:"summary"`
}

func parseGapAuditJSON(t *testing.T, out string) gapAuditJSON {
	t.Helper()
	var got gapAuditJSON
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &got); err != nil {
		t.Fatalf("JSON 파싱: %v — %s", err, out)
	}
	return got
}

func TestMaintainGapAudit(t *testing.T) {

	t.Run("임계 충족 클러스터는 응답·랜딩", func(t *testing.T) {
		f := newGapClusterFake(t, []db.GapCluster{{
			Anchor: "릴리스", Count: 3, Evidence: []int{201, 205, 209},
			Queries: []string{"릴리스 게이트 확인", "릴리스 서명", "릴리스 태그"},
		}})
		var calls []map[string]any
		injectLandGapCategory(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--gap-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		got := parseGapAuditJSON(t, out)
		if got.Status != "gap-audit" || got.Min != 3 || got.Count != 1 {
			t.Fatalf("응답 기본 필드 = %+v, want status/min 3/count 1: %s", got, out)
		}
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("clusters = %v, want 1건: %s", got.Clusters, out)
		}
		c := (*got.Clusters)[0]
		if c.Anchor != "릴리스" || c.Count != 3 || len(c.Queries) != 3 {
			t.Fatalf("clusters[0] = %+v", c)
		}
		if got.Summary == "" {
			t.Fatalf("summary 부재: %s", out)
		}
		if len(f.minGroups) != 1 || f.minGroups[0] != 3 {
			t.Fatalf("GapQueryClusters minGroup = %v, want curation_cluster_min 폴백 3", f.minGroups)
		}
		if len(calls) != 1 {
			t.Fatalf("랜딩 = %d회, want 1", len(calls))
		}
		rec := calls[0]
		if rec["anchor"] != "릴리스" || rec["count"] != 3 {
			t.Fatalf("랜딩 rec = %v", rec)
		}
		if q, _ := rec["queries"].([]string); len(q) != 3 || q[0] != "릴리스 게이트 확인" {
			t.Fatalf("랜딩 queries = %v", rec["queries"])
		}
		if ev, _ := rec["evidence"].([]int); len(ev) != 3 || ev[0] != 201 {
			t.Fatalf("랜딩 evidence = %v", rec["evidence"])
		}
	})

	t.Run("임계 미달 클러스터는 랜딩 미호출", func(t *testing.T) {
		f := newGapClusterFake(t, []db.GapCluster{{
			Anchor: "대시보드", Count: 2, Evidence: []int{301, 305},
			Queries: []string{"대시보드 검증", "대시보드 스캔"},
		}})
		var calls []map[string]any
		injectLandGapCategory(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--gap-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(calls) != 0 {
			t.Fatalf("미달 클러스터 랜딩 = %d회, want 0", len(calls))
		}
		got := parseGapAuditJSON(t, out)
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("미달도 관측 출력은 유지: %s", out)
		}
	})

	t.Run("조회 실패 시 clusters 생략·exit 0", func(t *testing.T) {
		f := newGapClusterFake(t, nil)
		f.clusterErr = errGapAuditProbe
		var calls []map[string]any
		injectLandGapCategory(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--gap-audit")
		if code != 0 {
			t.Fatalf("exit = %d, want 0: %s", code, out)
		}
		got := parseGapAuditJSON(t, out)
		if got.Clusters != nil {
			t.Fatalf("clusters 필드 존재, want 생략: %s", out)
		}
		if got.Status != "gap-audit" || got.Min != 3 || got.Count != 0 || got.Summary == "" {
			t.Fatalf("기존 필드 변동: %+v — %s", got, out)
		}
		if len(calls) != 0 {
			t.Fatalf("조회 실패 시 랜딩 = %d회, want 0", len(calls))
		}
	})

	t.Run("랜딩 실패 무시·출력 불변", func(t *testing.T) {
		f := newGapClusterFake(t, []db.GapCluster{{
			Anchor: "릴리스", Count: 3, Evidence: []int{201},
			Queries: []string{"릴리스 게이트 확인", "릴리스 서명", "릴리스 태그"},
		}})
		var calls []map[string]any
		injectLandGapCategory(t, &calls, errGapAuditProbe)
		out, code := runMaintainStoreArgs(t, f, "--gap-audit")
		if code != 0 {
			t.Fatalf("exit = %d, want 0(랜딩 실패 무시): %s", code, out)
		}
		got := parseGapAuditJSON(t, out)
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("랜딩 실패와 무관하게 clusters 출력: %s", out)
		}
		if len(calls) != 1 {
			t.Fatalf("랜딩 시도 = %d회, want 1", len(calls))
		}
	})

	t.Run("curation_cluster_min=-1 끔은 조회 스킵", func(t *testing.T) {
		f := newGapClusterFake(t, []db.GapCluster{{
			Anchor: "릴리스", Count: 3, Evidence: []int{201},
			Queries: []string{"릴리스 게이트 확인", "릴리스 서명", "릴리스 태그"},
		}})
		orig := f.queryFn
		f.queryFn = func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "FROM meta") && strings.Contains(sql, "SELECT") {
				return [][]any{{"curation_cluster_min", "-1"}}, nil
			}
			return orig(sql, args)
		}
		var calls []map[string]any
		injectLandGapCategory(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--gap-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(f.minGroups) != 0 {
			t.Fatalf("끔 상태에서 GapQueryClusters = %d회, want 0", len(f.minGroups))
		}
		if len(calls) != 0 {
			t.Fatalf("끔 상태에서 랜딩 = %d회, want 0", len(calls))
		}
		got := parseGapAuditJSON(t, out)
		if got.Clusters != nil {
			t.Fatalf("끔 상태에서 clusters 필드 존재, want 생략: %s", out)
		}
		if got.Min != -1 {
			t.Fatalf("min = %d, want -1(끔 표시)", got.Min)
		}
	})

	t.Run("응답 queries 직렬화 상한·랜딩 유지", func(t *testing.T) {
		f := newGapClusterFake(t, []db.GapCluster{{
			Anchor: "릴리스", Count: 3, Evidence: []int{201},
			Queries: []string{
				"릴리스 게이트 확인", "릴리스 서명 확인", "릴리스 태그 확인",
				"릴리스 배포 확인", "릴리스 포뮬러 확인", "릴리스 되돌리기 확인", "릴리스 문서 확인",
			},
		}})
		var calls []map[string]any
		injectLandGapCategory(t, &calls, nil)
		out, code := runMaintainStoreArgs(t, f, "--gap-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		got := parseGapAuditJSON(t, out)
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("clusters = %v, want 1건: %s", got.Clusters, out)
		}
		c := (*got.Clusters)[0]
		if len(c.Queries) != knowledge.GapCategoryQueriesCap {
			t.Fatalf("응답 queries = %d건, want 상한 %d", len(c.Queries), knowledge.GapCategoryQueriesCap)
		}
		if q, _ := calls[0]["queries"].([]string); len(q) != 7 {
			t.Fatalf("랜딩 queries = %d건, want 원본 7(상한은 응답 직렬화 전용)", len(q))
		}
	})

	t.Run("미지원 플래그는 usage exit 3", func(t *testing.T) {
		f := newGapClusterFake(t, nil)
		out, code := runMaintainStoreArgs(t, f, "--gap-audit", "--unknown-flag")
		if code != 3 {
			t.Fatalf("exit = %d, want 3(usage 오류): %s", code, out)
		}
	})
}
