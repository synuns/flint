package ops

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

var errCurationProbe = errors.New("curation probe error")

type curationClusterFake struct {
	*fakeMaintStore
	clusters   []db.CurationCluster
	clusterErr error
	clusterMin []int
	clusterBad []int
}

func (f *curationClusterFake) CurationClusters(ctx context.Context, minCount, minBad int) ([]db.CurationCluster, error) {
	f.clusterMin = append(f.clusterMin, minCount)
	f.clusterBad = append(f.clusterBad, minBad)
	if f.clusterErr != nil {
		return nil, f.clusterErr
	}
	return f.clusters, nil
}

func newCurationClusterFake(t *testing.T, clusters []db.CurationCluster) *curationClusterFake {
	t.Helper()
	f, _ := recallAuditFake(t, recallAuditRowsFixture())
	return &curationClusterFake{fakeMaintStore: f, clusters: clusters}
}

func injectLandCuration(t *testing.T, calls *[]map[string]any, batches *int, err error) {
	t.Helper()
	prev := landCurationCandidates
	landCurationCandidates = func(ctx context.Context, st wire.Store, recs []map[string]any) ([]int, error) {
		*batches++
		*calls = append(*calls, recs...)
		return make([]int, len(recs)), err
	}
	t.Cleanup(func() { landCurationCandidates = prev })
}

func runMaintainStoreArgs(t *testing.T, st wire.Store, args ...string) (string, int) {
	t.Helper()
	var out strings.Builder
	code := RunMaintain(context.Background(), st, args, nil, &out)
	return out.String(), code
}

type recallAuditCurationJSON struct {
	Status string `json:"status"`
	MinBad int    `json:"min_bad"`
	Count  int    `json:"count"`
	Items  []struct {
		ID        int    `json:"id"`
		Topic     string `json:"topic"`
		BadRecall int    `json:"bad_recall"`
		Recommend string `json:"recommend"`
	} `json:"items"`
	Summary  string `json:"summary"`
	Clusters *[]struct {
		Source string `json:"source"`
		Claim  string `json:"claim"`
		Count  int    `json:"count"`
	} `json:"clusters"`
}

func parseRecallAuditCuration(t *testing.T, out string) recallAuditCurationJSON {
	t.Helper()
	var got recallAuditCurationJSON
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &got); err != nil {
		t.Fatalf("JSON 파싱: %v — %s", err, out)
	}
	return got
}

func assertClusterThresholds(t *testing.T, f *curationClusterFake) {
	t.Helper()
	if len(f.clusterMin) != 1 || f.clusterMin[0] != 3 {
		t.Fatalf("CurationClusters minCount = %v, want curation_cluster_min=3", f.clusterMin)
	}
	if len(f.clusterBad) != 1 || f.clusterBad[0] != 2 {
		t.Fatalf("CurationClusters minBad = %v, want recall_audit_min_bad=2(무용 기준 통일)", f.clusterBad)
	}
}

func TestRecallAuditClusters(t *testing.T) {

	t.Run("임계 충족 클러스터는 응답·적립", func(t *testing.T) {
		f := newCurationClusterFake(t, []db.CurationCluster{{
			Source: "hook", Claim: "event", Count: 4, BadRecall: 4, Evidence: []int{31, 33, 35, 37},
			EvidenceTopics: []string{"데모 토픽 A", "데모 토픽 B", "데모 토픽 C", "데모 토픽 D"},
		}})
		var calls []map[string]any
		batches := 0
		injectLandCuration(t, &calls, &batches, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		got := parseRecallAuditCuration(t, out)
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("clusters = %v, want 1건: %s", got.Clusters, out)
		}
		c := (*got.Clusters)[0]
		if c.Source != "hook" || c.Claim != "event" || c.Count != 4 {
			t.Fatalf("clusters[0] = %+v, want hook/event/4", c)
		}
		assertClusterThresholds(t, f)
		if batches != 1 || len(calls) != 1 {
			t.Fatalf("적립 호출 = %d배치/%d건, want 1배치/1건", batches, len(calls))
		}
		rec := calls[0]
		if rec["source"] != "hook" || rec["claim"] != "event" || rec["count"] != 4 {
			t.Fatalf("적립 rec = %v", rec)
		}
		ev, _ := rec["evidence"].([]int)
		if len(ev) != 4 || ev[0] != 31 || ev[3] != 37 {
			t.Fatalf("적립 evidence = %v, want [31 33 35 37]", rec["evidence"])
		}
		p, _ := rec["proposal"].(string)
		if !strings.Contains(p, "hook") || !strings.Contains(p, "event") || !strings.Contains(p, "4행 무회상") {
			t.Fatalf("적립 proposal = %q, want source·claim·count 재진술", p)
		}
		if !strings.Contains(p, "데모 토픽 A") || !strings.Contains(p, "데모 토픽 B") {
			t.Fatalf("적립 proposal = %q, want 증거 토픽 예시 2건 포함", p)
		}
		if strings.Contains(p, "데모 토픽 C") {
			t.Fatalf("적립 proposal = %q, want 예시 상한 2", p)
		}
	})

	t.Run("다중 클러스터 적립은 1배치 커밋", func(t *testing.T) {
		f := newCurationClusterFake(t, []db.CurationCluster{
			{Source: "hook", Claim: "event", Count: 4, BadRecall: 4, Evidence: []int{31}, EvidenceTopics: []string{"데모 토픽 A"}},
			{Source: "mcp", Claim: "event", Count: 5, BadRecall: 5, Evidence: []int{41}, EvidenceTopics: []string{"데모 토픽 B"}},
		})
		var calls []map[string]any
		batches := 0
		injectLandCuration(t, &calls, &batches, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if batches != 1 {
			t.Fatalf("적립 배치 = %d회, want 1(클러스터당 커밋 금지)", batches)
		}
		if len(calls) != 2 {
			t.Fatalf("적립 후보 = %d건, want 2", len(calls))
		}
		if calls[0]["source"] != "hook" || calls[1]["source"] != "mcp" {
			t.Fatalf("적립 순서 = %v/%v, want hook 후 mcp", calls[0]["source"], calls[1]["source"])
		}
		got := parseRecallAuditCuration(t, out)
		if got.Clusters == nil || len(*got.Clusters) != 2 {
			t.Fatalf("clusters = %v, want 2건: %s", got.Clusters, out)
		}
	})

	t.Run("메타 없는 fresh DB 폴백 — 임계 3으로 적립", func(t *testing.T) {
		f := newCurationClusterFake(t, []db.CurationCluster{{
			Source: "hook", Claim: "event", Count: 3, BadRecall: 3, Evidence: []int{31},
			EvidenceTopics: []string{"데모 토픽 A"},
		}})
		orig := f.queryFn
		metaSelects := 0
		f.queryFn = func(sql string, args []any) ([][]any, error) {
			if strings.Contains(sql, "FROM meta") && strings.Contains(sql, "SELECT") {
				metaSelects++
				return nil, nil
			}
			return orig(sql, args)
		}
		var calls []map[string]any
		batches := 0
		injectLandCuration(t, &calls, &batches, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if metaSelects == 0 {
			t.Fatalf("thresholds 메타 조회 미발생 — fresh DB 시나리오 무효")
		}
		assertClusterThresholds(t, f)
		if len(calls) != 1 {
			t.Fatalf("fresh DB 적립 = %d건, want 1(Count 3 ≥ 폴백 3)", len(calls))
		}
	})

	t.Run("임계 미달 클러스터는 적립 미호출", func(t *testing.T) {
		f := newCurationClusterFake(t, []db.CurationCluster{{
			Source: "manual", Claim: "decision", Count: 2, BadRecall: 2, Evidence: []int{51},
		}})
		var calls []map[string]any
		batches := 0
		injectLandCuration(t, &calls, &batches, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		if len(calls) != 0 {
			t.Fatalf("미달 클러스터 적립 호출 = %d건, want 0: %v", len(calls), calls)
		}
		assertClusterThresholds(t, f)
	})

	t.Run("조회 실패 시 clusters 생략·기존 필드 불변", func(t *testing.T) {
		f := newCurationClusterFake(t, nil)
		f.clusterErr = errCurationProbe
		var calls []map[string]any
		batches := 0
		injectLandCuration(t, &calls, &batches, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		got := parseRecallAuditCuration(t, out)
		if got.Clusters != nil {
			t.Fatalf("clusters 필드 존재, want 생략: %s", out)
		}
		if got.Status != "recall-audit" || got.MinBad != 2 || got.Count != 2 || len(got.Items) != 2 || got.Summary == "" {
			t.Fatalf("기존 필드 변동: status=%q min_bad=%d count=%d items=%d: %s",
				got.Status, got.MinBad, got.Count, len(got.Items), out)
		}
		if len(calls) != 0 {
			t.Fatalf("조회 실패 시 적립 호출 = %d건, want 0", len(calls))
		}
	})

	t.Run("적립 실패 무시·stderr 경고·권고 출력 불변", func(t *testing.T) {
		f := newCurationClusterFake(t, []db.CurationCluster{{
			Source: "hook", Claim: "event", Count: 4, BadRecall: 4, Evidence: []int{31},
			EvidenceTopics: []string{"데모 토픽 A"},
		}})
		var calls []map[string]any
		batches := 0
		injectLandCuration(t, &calls, &batches, errCurationProbe)
		r, w, perr := os.Pipe()
		if perr != nil {
			t.Fatalf("os.Pipe: %v", perr)
		}
		saved := os.Stderr
		os.Stderr = w
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		w.Close()
		os.Stderr = saved
		warned, _ := io.ReadAll(r)
		if code != 0 {
			t.Fatalf("exit = %d, want 0(적립 실패 무시): %s", code, out)
		}
		if !strings.Contains(string(warned), "curation candidate accrual") {
			t.Fatalf("적립 실패 stderr 경고 부재: %q", warned)
		}
		got := parseRecallAuditCuration(t, out)
		if got.Clusters == nil || len(*got.Clusters) != 1 {
			t.Fatalf("clusters = %v, want 1건(적립 실패와 무관): %s", got.Clusters, out)
		}
		if got.Status != "recall-audit" || got.Count != 2 {
			t.Fatalf("권고 출력 변동: %s", out)
		}
	})

	t.Run("미구현 store는 기존 응답 그대로", func(t *testing.T) {
		f, _ := recallAuditFake(t, recallAuditRowsFixture())
		var calls []map[string]any
		batches := 0
		injectLandCuration(t, &calls, &batches, nil)
		out, code := runMaintainStoreArgs(t, f, "--recall-audit")
		if code != 0 {
			t.Fatalf("exit = %d: %s", code, out)
		}
		got := parseRecallAuditCuration(t, out)
		if got.Clusters != nil {
			t.Fatalf("clusters 필드 존재, want 생략: %s", out)
		}
		if got.Status != "recall-audit" || got.Count != 2 {
			t.Fatalf("기존 응답 변동: %s", out)
		}
		if len(calls) != 0 {
			t.Fatalf("미구현 store 적립 호출 = %d건, want 0", len(calls))
		}
	})
}
