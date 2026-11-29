package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func withDelayedUpdateServer(t *testing.T, delay time.Duration) *httptest.Server {
	t.Helper()
	done := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/synuns/flint/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(delay):
		case <-done:
		}
		w.Header().Set("ETag", `"slow"`)
		fmt.Fprint(w, `{"tag_name":"v9.9.9","assets":[]}`)
	})
	srv := httptest.NewServer(mux)
	prevClient := updateClientFn
	updateClientFn = func(timeout time.Duration) *http.Client {
		c := srv.Client()
		c.Timeout = timeout
		return c
	}
	prev := updateAPIBase
	updateAPIBase = srv.URL
	t.Cleanup(func() {
		close(done)
		updateAPIBase = prev
		updateClientFn = prevClient
		srv.Close()
	})
	return srv
}

func TestMaybeUpdateNoticeSlowFetchBounded(t *testing.T) {
	withFakeVersion(t, "0.1.0")
	t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
	withDelayedUpdateServer(t, 10*time.Second)
	stale := time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339)
	writeUpdateCache(t, updateCache{Latest: "0.0.1", CheckedAt: stale})

	start := time.Now()
	got := maybeUpdateNotice()
	elapsed := time.Since(start)
	if got != "" {
		t.Errorf("만료+느린 서버 조용히 위반: %q", got)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("공지 fetch 블록 %v — 세션훅 상한(500ms 상당) 초과", elapsed)
	}
	if after := readUpdateCache(t); after.CheckedAt != stale {
		t.Errorf("실패 시 캐시 침범: %+v", after)
	}
}

func TestMaybeUpdateNoticeFastFetchNoticeTextUnchanged(t *testing.T) {
	withFakeVersion(t, "0.1.0")
	t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
	withDelayedUpdateServer(t, 0)
	stale := time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339)
	writeUpdateCache(t, updateCache{Latest: "0.0.1", CheckedAt: stale})

	got := maybeUpdateNotice()
	if !strings.HasPrefix(got, "[flint] new version v9.9.9 — flint update") {
		t.Errorf("공지 문구 불변 위반: %q", got)
	}
	if !strings.Contains(got, "checked ") {
		t.Errorf("checked 표기 유실: %q", got)
	}
	if after := readUpdateCache(t); after.Latest != "9.9.9" {
		t.Errorf("정상 경로 캐시 갱신 실패: %+v", after)
	}
}

func TestFetchLatestVersionKeepsLongTimeout(t *testing.T) {
	withFakeVersion(t, "0.1.0")
	t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
	withDelayedUpdateServer(t, 800*time.Millisecond)
	stale := time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339)
	writeUpdateCache(t, updateCache{Latest: "0.0.1", CheckedAt: stale})

	if got := maybeUpdateNotice(); got != "" {
		t.Fatalf("800ms 지연은 공지 상한 초과 — 조용히 위반: %q", got)
	}
	latest, err := fetchLatestVersion()
	if err != nil || latest != "9.9.9" {
		t.Fatalf("본체 update 경로 타임아웃 단축됨: latest=%q err=%v", latest, err)
	}
}
