package wire

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
)

func readSourceFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("소스 읽기 실패 %s: %v", path, err)
	}
	return string(b)
}

func TestSpecialListsInRegistry(t *testing.T) {
	for _, name := range []string{"version", "teardown", "mcp", "update", "seed", "engine"} {
		if !nilStoreCommand(name) {
			t.Errorf("nilStoreCommand(%q)=false, want true", name)
		}
	}
	for _, name := range []string{"write", "read", "hot", "setup", "compact", "nudge", "tuning", "report", "import", "no-such-cmd"} {
		if nilStoreCommand(name) {
			t.Errorf("nilStoreCommand(%q)=true, want false", name)
		}
	}

	regSrc := readSourceFile(t, "registry.go")
	for _, name := range []string{"version", "teardown", "mcp", "update", "seed", "engine"} {
		if !strings.Contains(regSrc, `"`+name+`"`) {
			t.Errorf("특수 커맨드 %q이 registry.go 목록에 없음", name)
		}
	}
	runSrc := readSourceFile(t, "run.go")
	for _, name := range []string{"version", "teardown", "mcp", "update", "seed", "engine"} {
		if strings.Contains(runSrc, `cmd == "`+name+`"`) {
			t.Errorf("특수 커맨드 %q이 run.go에 하드코딩 잔존 — registry.go 이관 필요", name)
		}
	}
}

func TestRegisterOnceSameHandlerIdempotent(t *testing.T) {
	stub := func(ctx context.Context, st Store, args []string, stdin io.Reader, stdout io.Writer) int { return 1 }
	name := "register-once-probe"
	Register(name, stub)
	t.Cleanup(func() { Unregister(name) })
	Register(name, stub)
	h, ok := Lookup(name)
	if !ok {
		t.Fatalf("재등록 후 Lookup(%q) 실패", name)
	}
	var out strings.Builder
	if code := h(nil, nil, nil, strings.NewReader(""), &out); code != 1 {
		t.Fatalf("동일 핸들러 재등록 후 exit=%d, want 1 — 등록 1회 가드가 등록체를 보존해야 함", code)
	}
}

func TestRegisterOnceDifferentHandlerOverrides(t *testing.T) {
	stub := func(ctx context.Context, st Store, args []string, stdin io.Reader, stdout io.Writer) int { return 1 }
	other := func(ctx context.Context, st Store, args []string, stdin io.Reader, stdout io.Writer) int { return 2 }
	name := "register-once-override"
	Register(name, stub)
	t.Cleanup(func() { Unregister(name) })
	Register(name, other)
	h, ok := Lookup(name)
	if !ok {
		t.Fatalf("재등록 후 Lookup(%q) 실패", name)
	}
	var out strings.Builder
	if code := h(nil, nil, nil, strings.NewReader(""), &out); code != 2 {
		t.Fatalf("재등록 핸들러 exit=%d, want 2", code)
	}
}

func TestRegisterOnceSingleSiteForWriteHot(t *testing.T) {
	rootSrc := readSourceFile(t, "../cli/root.go")
	knSrc := readSourceFile(t, "../knowledge/knowledge.go")
	for _, name := range []string{"write", "hot"} {
		total := strings.Count(rootSrc, `Register("`+name+`"`) + strings.Count(knSrc, `Register("`+name+`"`)
		if total != 1 {
			t.Errorf("%q 등록 부위=%d곳, want 1 — root.go·knowledge.go 이중 등록", name, total)
		}
	}
	if !strings.Contains(knSrc, `wire.Register("read"`) {
		t.Error("knowledge.go에 read 등록 없음 — knowledge 패키지 Lookup(\"read\") 의존")
	}
	if !strings.Contains(rootSrc, `Register("read", func(`) {
		t.Error("root.go의 read 등록이 래퍼 형태 아님 — TUI 계층 등록이어야 함")
	}
}
