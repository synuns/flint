package i18n_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/i18n"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/wire"
)

func TestUsageKeysCoverOrder(t *testing.T) {
	for _, lang := range []string{"en", "ko"} {
		cat, ok := i18n.Catalog[lang]
		if !ok || len(cat) == 0 {
			t.Fatalf("카탈로그 %s 없음", lang)
		}
		for _, cmd := range wire.UsageOrder() {
			key := "usage." + cmd
			if _, ok := cat[key]; !ok {
				t.Errorf("%s 카탈로그에 %q 없음 — usageOrder 전 커버 필요", lang, key)
			}
		}
	}
}

func TestStateUsageI18n(t *testing.T) {
	t.Setenv("FLINT_LANG", "ko")
	var out bytes.Buffer
	if code := knowledge.RunState(context.Background(), nil, nil, nil, &out); code != 3 {
		t.Fatalf("빈 인자 exit=%d, want 3", code)
	}
	if !strings.Contains(out.String(), "사용법: flint state") {
		t.Errorf("ko usage.state 미주입: %s", out.String())
	}
	t.Setenv("FLINT_LANG", "en")
	out.Reset()
	if code := knowledge.RunState(context.Background(), nil, nil, nil, &out); code != 3 {
		t.Fatalf("빈 인자 exit=%d, want 3", code)
	}
	if !strings.Contains(out.String(), "usage: flint state") {
		t.Errorf("en usage.state 미주입: %s", out.String())
	}
}

func TestUsageMaintainDocumentsGapAudit(t *testing.T) {
	for _, lang := range []string{"en", "ko"} {
		cat, ok := i18n.Catalog[lang]
		if !ok {
			t.Fatalf("카탈로그 %s 없음", lang)
		}
		if !strings.Contains(cat["usage.maintain"], "--gap-audit") {
			t.Errorf("%s usage.maintain에 --gap-audit 누락: %s", lang, cat["usage.maintain"])
		}
	}
}
