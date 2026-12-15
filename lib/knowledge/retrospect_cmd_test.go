package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeIncidentFixture(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "incidents.jsonl")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("픽스처 작성 실패: %v", err)
	}
	return path
}

func retrospectCmdFixture() string {
	var b strings.Builder
	b.WriteString(`{"kind":"rule-block","tool":"Edit","command":"합성 데모 규칙 블록 커맨드 회고 요약 첫 번째 항목이며 최소 길이를 넘기는 위한 덧붙임 문장입니다"}` + "\n")
	b.WriteString(`{"kind":"probe","tool":"Bash","command":"probe 기록은 스킵되어야 한다"}` + "\n")
	b.WriteString(`{"kind":"rule-rewrite","tool":"Edit","command":"합성 데모 규칙 재작성 커맨드 회고 요약 두 번째 항목이며 역시 최소 길이를 넘기는 위한 덧붙임 문장입니다"}` + "\n")
	b.WriteString(`{"kind":"rule-block","tool":"Edit","command":"짧은 요약"}` + "\n")
	return b.String()
}

func retrospectSummaryLine(t *testing.T, out string) map[string]any {
	t.Helper()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 1 {
		t.Fatalf("출력 없음: %q", out)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &m); err != nil {
		t.Fatalf("요약 JSON 파싱 실패: %q: %v", lines[len(lines)-1], err)
	}
	return m
}

func stubRetrospectGit(t *testing.T, log string) {
	t.Helper()
	orig := retrospectGitLog
	retrospectGitLog = func(ctx context.Context, since string) (string, error) { return log, nil }
	t.Cleanup(func() { retrospectGitLog = orig })
}

func TestRunRetrospectDryRunDefault(t *testing.T) {
	ctx := context.Background()
	stubRetrospectGit(t, "")
	path := writeIncidentFixture(t, retrospectCmdFixture())
	f := &fakeStore{}
	var out strings.Builder
	code := RunRetrospect(ctx, f, []string{path}, nil, &out)
	if code != 0 {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("출력 %d줄, want JSONL 3줄+요약 1줄: %q", len(lines), out.String())
	}
	wantStates := []string{"added", "added", "rejected"}
	addedRows := 0
	for i, ln := range lines[:3] {
		var cand map[string]any
		if err := json.Unmarshal([]byte(ln), &cand); err != nil {
			t.Fatalf("후보 %d JSON 파싱 실패: %q: %v", i, ln, err)
		}
		for _, key := range []string{"topic", "summary", "claim", "origin", "state"} {
			if _, ok := cand[key].(string); !ok {
				t.Errorf("후보 %d에 %s 필드 부재: %q", i, key, ln)
			}
		}
		if cand["state"] != wantStates[i] {
			t.Errorf("후보 %d state = %v, want %s", i, cand["state"], wantStates[i])
		}
		if cand["state"] == "added" {
			addedRows++
		}
		if !strings.HasPrefix(cand["origin"].(string), "retrospect:incident:incident:L") {
			t.Errorf("후보 %d origin = %v", i, cand["origin"])
		}
	}
	sum := retrospectSummaryLine(t, out.String())
	if sum["status"] != "dry-run" {
		t.Errorf("status = %v, want dry-run", sum["status"])
	}
	if sum["would_add"] != float64(addedRows) {
		t.Errorf("would_add = %v, want JSONL added 행 수 %d", sum["would_add"], addedRows)
	}
	if sum["rejected"] != float64(1) {
		t.Errorf("rejected = %v, want 1", sum["rejected"])
	}
	if sum["next"] != "run with --commit to apply" {
		t.Errorf("next = %v", sum["next"])
	}
	if len(f.inserted) != 0 {
		t.Fatalf("dry-run인데 %d행 기록됨", len(f.inserted))
	}
	stateCounts := map[string]int{}
	for _, s := range wantStates {
		stateCounts[s]++
	}
	items := ParseIncidentLines([]byte(retrospectCmdFixture()))
	rep, err := LandRetrospect(ctx, f, items, 50, 40, false)
	if err != nil {
		t.Fatalf("LandRetrospect 동치 검증: %v", err)
	}
	if rep.Added != stateCounts["added"] || rep.Rejected != stateCounts["rejected"] {
		t.Fatalf("집계/LandRetrospect 리포트 불일치: %+v vs %v", rep, stateCounts)
	}

	t.Run("test_existing_hash_row_skipped_state", func(t *testing.T) {
		stubRetrospectGit(t, "")
		path := writeIncidentFixture(t, retrospectCmdFixture())
		f := &fakeStore{exists: true}
		var out strings.Builder
		if code := RunRetrospect(ctx, f, []string{path}, nil, &out); code != 0 {
			t.Fatalf("exit=%d out=%s", code, out.String())
		}
		first := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")[0]
		var cand map[string]any
		if err := json.Unmarshal([]byte(first), &cand); err != nil {
			t.Fatalf("후보 JSON 파싱 실패: %q: %v", first, err)
		}
		if cand["state"] != "skipped" {
			t.Fatalf("state = %v, want skipped(기존 해시)", cand["state"])
		}
	})
}

func TestRunRetrospectCommitApplies(t *testing.T) {
	ctx := context.Background()
	stubRetrospectGit(t, "")
	path := writeIncidentFixture(t, retrospectCmdFixture())
	f := &fakeStore{}
	var out strings.Builder
	code := RunRetrospect(ctx, f, []string{path, "--commit"}, nil, &out)
	if code != 0 {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
	sum := retrospectSummaryLine(t, out.String())
	if sum["status"] != "ok" {
		t.Fatalf("status = %v, want ok: %v", sum["status"], out.String())
	}
	if sum["added"] != float64(2) {
		t.Errorf("added = %v, want 2", sum["added"])
	}
	if len(f.inserted) != 2 {
		t.Fatalf("적입 %d행, want 2행", len(f.inserted))
	}
	for _, rec := range f.inserted {
		if rec["status"] != "pending" {
			t.Errorf("status = %v, want pending", rec["status"])
		}
		if o, _ := rec["origin"].(string); !strings.HasPrefix(o, "retrospect:incident:") {
			t.Errorf("origin = %q", o)
		}
	}
}

func TestRunRetrospectNoSourceUsageError(t *testing.T) {
	ctx := context.Background()
	f := &fakeStore{}
	var out strings.Builder
	code := RunRetrospect(ctx, f, []string{"--source", "incident"}, nil, &out)
	if code != 3 {
		t.Fatalf("exit=%d, want 3: %s", code, out.String())
	}
	if !strings.Contains(out.String(), "no source") {
		t.Fatalf("no source 오류 미출력: %s", out.String())
	}
	if len(f.inserted) != 0 {
		t.Fatalf("적입 %d행, want 0행", len(f.inserted))
	}
}

func TestRunRetrospectAddSourceRegisters(t *testing.T) {
	ctx := context.Background()
	f := &fakeStore{}
	var out strings.Builder
	code := RunRetrospect(ctx, f, []string{"--add-source", "/demo/retrospect/incidents.jsonl"}, nil, &out)
	if code != 0 {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
	sum := retrospectSummaryLine(t, out.String())
	if sum["status"] != "set" {
		t.Fatalf("status = %v, want set: %v", sum["status"], out.String())
	}
	sawInsert := false
	for _, c := range f.queryLog {
		if strings.Contains(c.SQL, "INSERT INTO meta") {
			sawInsert = true
			if len(c.Args) < 2 || c.Args[0] != "retrospect_sources" {
				t.Fatalf("meta upsert 인자 = %v, want retrospect_sources", c.Args)
			}
			if !strings.Contains(c.Args[1].(string), "/demo/retrospect/incidents.jsonl") {
				t.Fatalf("등록 값 = %v", c.Args[1])
			}
		}
	}
	if !sawInsert {
		t.Fatalf("meta 등록 SQL 미실행: %s", out.String())
	}
	if len(f.inserted) != 0 {
		t.Fatalf("등록만인데 %d행 적입됨", len(f.inserted))
	}
}

func TestRunRetrospectGitSource(t *testing.T) {
	ctx := context.Background()
	orig := retrospectGitLog
	defer func() { retrospectGitLog = orig }()
	retrospectGitLog = func(ctx context.Context, since string) (string, error) {
		if since != "168h" {
			t.Errorf("since = %q, want 168h", since)
		}
		return "abc1234\x1f2026-12-01\x1ffix: 인코딩 회귀 테스트 추가\x1f합성 데모 본문 회고 요약 커밋 설명으로 최소 길이를 넘기기 위한 덧붙임 문장을 함께 둡니다", nil
	}
	f := &fakeStore{}
	var out strings.Builder
	code := RunRetrospect(ctx, f, []string{"--source", "git", "--since", "168h"}, nil, &out)
	if code != 0 {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
	sum := retrospectSummaryLine(t, out.String())
	if sum["would_add"] != float64(1) {
		t.Fatalf("would_add = %v, want 1: %v", sum["would_add"], out.String())
	}
}

func TestRunRetrospectBudgetStopRemainderRejected(t *testing.T) {
	ctx := context.Background()
	stubRetrospectGit(t, "")
	path := writeIncidentFixture(t, retrospectCmdFixture())
	f := &fakeStore{}
	var out strings.Builder
	if code := RunRetrospect(ctx, f, []string{path, "--budget", "1"}, nil, &out); code != 0 {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("출력 %d줄, want 4줄: %q", len(lines), out.String())
	}
	wantStates := []string{"added", "rejected", "rejected"}
	for i, want := range wantStates {
		var cand map[string]any
		if err := json.Unmarshal([]byte(lines[i]), &cand); err != nil {
			t.Fatalf("후보 %d JSON 파싱 실패: %q: %v", i, lines[i], err)
		}
		if cand["state"] != want {
			t.Errorf("후보 %d state = %v, want %s", i, cand["state"], want)
		}
	}
	sum := retrospectSummaryLine(t, out.String())
	if sum["would_add"] != float64(1) || sum["rejected"] != float64(2) {
		t.Fatalf("요약 = %v, want would_add=1 rejected=2", sum)
	}
}

func TestRunRetrospectSourceReadErrors(t *testing.T) {
	ctx := context.Background()
	f := &fakeStore{}
	var out strings.Builder
	code := RunRetrospect(ctx, f, []string{"/nonexistent/demo/incidents.jsonl", "--source", "incident"}, nil, &out)
	if code != 3 {
		t.Fatalf("부재 경로 exit=%d, want 3: %s", code, out.String())
	}
	orig := retrospectGitLog
	defer func() { retrospectGitLog = orig }()
	retrospectGitLog = func(ctx context.Context, since string) (string, error) {
		return "", errors.New("git 실행 실패(합성)")
	}
	f2 := &fakeStore{}
	var out2 strings.Builder
	code = RunRetrospect(ctx, f2, []string{"--source", "git"}, nil, &out2)
	if code != 3 {
		t.Fatalf("git log 실패 exit=%d, want 3: %s", code, out2.String())
	}
	if len(f2.inserted) != 0 {
		t.Fatalf("적입 %d행, want 0행", len(f2.inserted))
	}
}

func TestRunRetrospectFlagValidation(t *testing.T) {
	ctx := context.Background()
	cases := [][]string{
		{"--budget", "0"},
		{"--budget", "abc"},
		{"--source", "transcript"},
		{"--bogus"},
	}
	for _, args := range cases {
		f := &fakeStore{}
		var out strings.Builder
		if code := RunRetrospect(ctx, f, args, nil, &out); code != 3 {
			t.Errorf("%v exit=%d, want 3: %s", args, code, out.String())
		}
		if len(f.inserted) != 0 {
			t.Errorf("%v — 적입 발생", args)
		}
	}
}
