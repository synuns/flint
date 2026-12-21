package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/synuns/flint/lib/wire"
)

func pendingDemoStore() *fakeStore {
	return &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "status = 'pending'") {
			return [][]any{{7, "demo topic alpha", "demo summary alpha", "hook", time.Now().UTC().Add(-24 * time.Hour), "0.85"}}, nil
		}
		return nil, nil
	}}
}

func pendingFirstJSONLine(t *testing.T, s string) map[string]any {
	t.Helper()
	line := strings.TrimRight(s, "\n")
	if !strings.HasPrefix(line, "{") {
		t.Fatalf("출력이 JSON 라인이 아님: %q", s)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(line), &doc); err != nil {
		t.Fatalf("JSON 파싱 실패: %v (%q)", err, s)
	}
	return doc
}

func TestPendingDefaultsToJson(t *testing.T) {
	var out bytes.Buffer
	if code := runPendingEntry(context.Background(), pendingDemoStore(), nil,
		strings.NewReader(""), &out); code != 0 {
		t.Fatalf("exit = %d, want 0 (out: %s)", code, out.String())
	}
	doc := pendingFirstJSONLine(t, out.String())
	if doc["status"] != "ok" {
		t.Fatalf("status = %v, want ok", doc["status"])
	}
	items, _ := doc["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items 길이 = %d, want 1: %s", len(items), out.String())
	}
	if strings.Contains(out.String(), "\n") && strings.Count(out.String(), "\n") != 1 {
		t.Fatalf("출력이 단일 JSON 라인이 아님: %q", out.String())
	}
}

func TestPendingDefaultsToJsonMatchesJsonFlag(t *testing.T) {
	var base, flag bytes.Buffer
	if code := runPendingEntry(context.Background(), pendingDemoStore(), nil,
		strings.NewReader(""), &base); code != 0 {
		t.Fatalf("기본 exit = %d: %s", code, base.String())
	}
	if code := runPendingEntry(context.Background(), pendingDemoStore(), []string{"--json"},
		strings.NewReader(""), &flag); code != 0 {
		t.Fatalf("--json exit = %d: %s", code, flag.String())
	}
	if base.String() != flag.String() {
		t.Fatalf("기본 출력과 --json 출력 불일치:\nbase: %q\njson: %q", base.String(), flag.String())
	}
}

func TestPendingShadowPromoteUnchanged(t *testing.T) {
	t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
	st := pendingDemoStore()
	var out bytes.Buffer
	if code := runPendingEntry(context.Background(), st, []string{"--shadow-promote"},
		strings.NewReader(""), &out); code != 0 {
		t.Fatalf("exit = %d: %s", code, out.String())
	}
	if !strings.HasPrefix(out.String(), "{\"status\":\"shadow\"") {
		t.Fatalf("쉐도우 리포트 이탈: %q", out.String())
	}
	if !strings.Contains(out.String(), "\"excluded_preference\":0") {
		t.Fatalf("excluded_preference 부재: %q", out.String())
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(strings.TrimRight(out.String(), "\n")), &doc); err != nil {
		t.Fatalf("JSON 파싱 실패: %v (%q)", err, out.String())
	}
	if doc["status"] != "shadow" {
		t.Fatalf("status = %v, want shadow", doc["status"])
	}
	for _, q := range st.queries {
		u := strings.ToUpper(q)
		if strings.Contains(u, "INSERT INTO") || strings.Contains(u, "UPDATE ") || strings.Contains(u, "DELETE FROM") {
			t.Errorf("관측 전용 위반 — 변경 SQL 실행: %s", q)
		}
	}
}

func TestPendingTUIFlagRemoved(t *testing.T) {
	var out bytes.Buffer
	if code := runPendingEntry(context.Background(), pendingDemoStore(), []string{"--tui"},
		strings.NewReader(""), &out); code != 3 {
		t.Fatalf("--tui exit = %d, want 3 (out: %s)", code, out.String())
	}
	if !strings.Contains(out.String(), "unknown flag") {
		t.Fatalf("unknown flag 에러 부재: %q", out.String())
	}
	if !strings.Contains(out.String(), "usage: flint pending [--json]") {
		t.Fatalf("usage 안내 부재: %q", out.String())
	}
	if !strings.Contains(out.String(), `"error":"usage"`) {
		t.Fatalf("error:usage 여야 함: %q", out.String())
	}
}

func TestPendingUnknownFlagRegression(t *testing.T) {
	var out bytes.Buffer
	if code := runPendingEntry(context.Background(), pendingDemoStore(), []string{"--bogus"},
		strings.NewReader(""), &out); code != 3 {
		t.Fatalf("unknown flag exit = %d, want 3", code)
	}
	if !strings.Contains(out.String(), "unknown flag") {
		t.Fatalf("unknown flag 에러 부재: %q", out.String())
	}
}

func TestPendingEntryRegistered(t *testing.T) {
	h, ok := wire.Lookup("pending")
	if !ok {
		t.Fatal("pending not registered")
	}
	var out bytes.Buffer
	if code := h(context.Background(), pendingDemoStore(), nil,
		strings.NewReader(""), &out); code != 0 {
		t.Fatalf("registry dispatch exit = %d (out: %s)", code, out.String())
	}
	if !strings.Contains(out.String(), `"status":"ok"`) {
		t.Fatalf("registry dispatch 출력 = %q, want machine JSON", out.String())
	}
}
