package ops

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

var errSharpenProbe = errors.New("sharpen probe error")

type sharpenFake struct {
	*fakeMaintStore
	clusters   []db.CurationCluster
	subgroups  []db.Subgroup
	subErr     error
	subCalls   [][2]int
	subKeys    []string
	splitCalls int
}

func (f *sharpenFake) CurationClusters(ctx context.Context, minCount, minBad int) ([]db.CurationCluster, error) {
	f.splitCalls++
	return f.clusters, nil
}

func (f *sharpenFake) ClusterSubgroups(ctx context.Context, source, claim string, minBad, minGroup int) ([]db.Subgroup, error) {
	f.subCalls = append(f.subCalls, [2]int{minBad, minGroup})
	f.subKeys = append(f.subKeys, source+"|"+claim)
	if f.subErr != nil {
		return nil, f.subErr
	}
	return f.subgroups, nil
}

func newSharpenFake(t *testing.T, clusters []db.CurationCluster, subgroups []db.Subgroup) *sharpenFake {
	t.Helper()
	f, _ := recallAuditFake(t, recallAuditRowsFixture())
	return &sharpenFake{fakeMaintStore: f, clusters: clusters, subgroups: subgroups}
}

type sharpenCalls struct {
	land    []map[string]any
	refresh []map[string]any
	subs    []map[string]any
}

func injectSharpen(t *testing.T, calls *sharpenCalls, landErr, refreshErr, subErr error) {
	t.Helper()
	prevLand, prevRefresh, prevSub := landCurationCandidates, refreshCurationCandidate, landCurationSubCandidate
	landCurationCandidates = func(ctx context.Context, st wire.Store, recs []map[string]any) ([]int, error) {
		for _, r := range recs {
			calls.land = append(calls.land, r)
		}
		if landErr != nil {
			return nil, landErr
		}
		ids := make([]int, len(recs))
		for i := range ids {
			ids[i] = 77 + i
		}
		return ids, nil
	}
	refreshCurationCandidate = func(ctx context.Context, st wire.Store, id, count int, lastObserved string) (int64, error) {
		calls.refresh = append(calls.refresh, map[string]any{"id": id, "count": count, "last": lastObserved})
		return 1, refreshErr
	}
	landCurationSubCandidate = func(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
		calls.subs = append(calls.subs, rec)
		return 0, subErr
	}
	t.Cleanup(func() {
		landCurationCandidates, refreshCurationCandidate, landCurationSubCandidate = prevLand, prevRefresh, prevSub
	})
}

func sharpenCluster() db.CurationCluster {
	return db.CurationCluster{
		Source: "hook", Claim: "event", Count: 4, BadRecall: 4,
		Evidence: []int{31, 33, 35, 37},
	}
}

func TestRecallAuditSharpen(t *testing.T) {

	t.Run("pending 후보 갱신 1회·미분할 미파생", func(t *testing.T) {
		f := newSharpenFake(t, []db.CurationCluster{sharpenCluster()}, nil)
		var calls sharpenCalls
		injectSharpen(t, &calls, nil, nil, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(calls.land) != 1 {
			t.Fatalf("L1 적립 = %d회, want 1", len(calls.land))
		}
		if len(calls.refresh) != 1 {
			t.Fatalf("후보 갱신 = %d회, want 1", len(calls.refresh))
		}
		r := calls.refresh[0]
		if r["id"] != 77 || r["count"] != 4 {
			t.Fatalf("갱신 rec = %v, want id 77·count 4", r)
		}
		last, _ := r["last"].(string)
		if _, err := time.Parse(time.RFC3339, last); err != nil {
			t.Fatalf("lastObserved = %q, want RFC3339", last)
		}
		if len(calls.subs) != 0 {
			t.Fatalf("L2 파생 = %d회, want 0(분할 미관측)", len(calls.subs))
		}
		got := parseRecallAuditCuration(t, out)
		if got.Status != "recall-audit" || got.MinBad != 2 || got.Count != 2 || got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("권고 스키마 변동: %+v", got)
		}
	})

	t.Run("분할 관측 시 그룹별 L2 파생", func(t *testing.T) {
		f := newSharpenFake(t, []db.CurationCluster{sharpenCluster()}, []db.Subgroup{
			{Pattern: "릴리스", Topics: []string{"릴리스 게이트 데모", "릴리스 서명 데모", "릴리스 태그 데모"}, Count: 3},
			{Pattern: "대시보드", Topics: []string{"대시보드 검증 데모", "대시보드 스캔 데모", "대시보드 대비 데모"}, Count: 3},
		})
		var calls sharpenCalls
		injectSharpen(t, &calls, nil, nil, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(f.subCalls) != 1 {
			t.Fatalf("ClusterSubgroups = %d회, want 1", len(f.subCalls))
		}
		if f.subCalls[0][0] != 2 || f.subCalls[0][1] != 3 {
			t.Fatalf("subgroups 인자 = %v, want minBad 2·minGroup 폴백 3", f.subCalls[0])
		}
		if len(calls.subs) != 2 {
			t.Fatalf("L2 파생 = %d회, want 2그룹", len(calls.subs))
		}
		first := calls.subs[0]
		if first["subpattern"] != "릴리스" || first["parent_id"] != 77 {
			t.Fatalf("L2 rec[0] = %v, want subpattern 릴리스·parent_id 77", first)
		}
		topics, _ := first["topics"].([]string)
		if len(topics) != 3 || topics[0] != "릴리스 게이트 데모" {
			t.Fatalf("L2 topics = %v", first["topics"])
		}
		if first["source"] != "hook" || first["claim"] != "event" || first["count"] != 3 {
			t.Fatalf("L2 rec[0] 축 불일치: %v", first)
		}
		if calls.subs[1]["subpattern"] != "대시보드" {
			t.Fatalf("L2 rec[1] = %v", calls.subs[1])
		}
		got := parseRecallAuditCuration(t, out)
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("clusters 출력 변동: %s", out)
		}
	})

	t.Run("L2 파생 실패 무시·출력 불변", func(t *testing.T) {
		f := newSharpenFake(t, []db.CurationCluster{sharpenCluster()}, []db.Subgroup{
			{Pattern: "릴리스", Topics: []string{"릴리스 게이트 데모"}, Count: 3},
			{Pattern: "대시보드", Topics: []string{"대시보드 검증 데모"}, Count: 3},
		})
		var calls sharpenCalls
		injectSharpen(t, &calls, nil, nil, errSharpenProbe)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d, want 0(파생 실패 무시): %s", code, out)
		}
		if len(calls.subs) != 2 {
			t.Fatalf("파생 시도 = %d회, want 2", len(calls.subs))
		}
		got := parseRecallAuditCuration(t, out)
		if got.Status != "recall-audit" || got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("출력 변동: %s", out)
		}
	})

	t.Run("curation_split_min=-1 끔은 분할 조회 스킵", func(t *testing.T) {
		f := newSharpenFake(t, []db.CurationCluster{sharpenCluster()}, []db.Subgroup{
			{Pattern: "릴리스", Topics: []string{"릴리스 게이트 데모"}, Count: 3},
		})
		orig := f.queryFn
		f.queryFn = func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "FROM meta") && strings.Contains(sql, "SELECT") {
				return [][]any{{"curation_split_min", "-1"}}, nil
			}
			return orig(sql, args)
		}
		var calls sharpenCalls
		injectSharpen(t, &calls, nil, nil, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(f.subCalls) != 0 {
			t.Fatalf("끔 상태에서 ClusterSubgroups = %d회, want 0", len(f.subCalls))
		}
		if len(calls.subs) != 0 {
			t.Fatalf("끔 상태에서 L2 파생 = %d회, want 0", len(calls.subs))
		}
		if len(calls.refresh) != 1 {
			t.Fatalf("갱신 = %d회, want 1(끔은 분할에만 적용)", len(calls.refresh))
		}
	})

	t.Run("후보 갱신 실패 무시", func(t *testing.T) {
		f := newSharpenFake(t, []db.CurationCluster{sharpenCluster()}, nil)
		var calls sharpenCalls
		injectSharpen(t, &calls, nil, errSharpenProbe, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d, want 0(갱신 실패 무시): %s", code, out)
		}
		if len(calls.refresh) != 1 {
			t.Fatalf("갱신 시도 = %d회, want 1", len(calls.refresh))
		}
		got := parseRecallAuditCuration(t, out)
		if got.Status != "recall-audit" || got.Clusters == nil {
			t.Fatalf("출력 변동: %s", out)
		}
	})
}
