package knowledge

import (
	"context"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/store"
)

func TestSourceVocabularyIncludesVaultDigest(t *testing.T) {
	found := false
	for _, s := range SourceVocabulary() {
		if s == "vault_digest" {
			found = true
		}
	}
	if !found {
		t.Fatalf("SourceVocabulary() = %v, want vault_digest included", SourceVocabulary())
	}
}

func TestVaultDigestPending(t *testing.T) {
	f := &fakeStore{}
	out, code := run(t, f, []string{"knowledge", "--source", "vault_digest"},
		`{"topic":"demo-vault-digest","summary":"synthetic demo vault digest claim","confidence":0.7,"claim":"lesson"}`)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (out: %s)", code, out)
	}
	if len(f.inserted) != 1 {
		t.Fatalf("inserted = %d, want 1", len(f.inserted))
	}
	if got := f.inserted[0]["status"]; got != "pending" {
		t.Errorf("status = %v, want pending (conf<0.8)", got)
	}
}

func TestUnknownSourceRejected(t *testing.T) {
	f := &fakeStore{}
	out, code := run(t, f, []string{"knowledge", "--source", "nonsense"},
		`{"topic":"demo-unknown-source","summary":"synthetic demo unknown source","confidence":0.9}`)
	if code != 3 {
		t.Fatalf("exit = %d, want 3 (out: %s)", code, out)
	}
	if !strings.Contains(out, "source") {
		t.Errorf("out = %q, want source error", out)
	}
	if len(f.inserted) != 0 {
		t.Errorf("inserted = %d, want 0", len(f.inserted))
	}
}

func TestVaultDigestThresholdDefaults(t *testing.T) {
	def := store.DefaultThresholds()
	if def.VaultDigestConfidence != 0.6 {
		t.Errorf("VaultDigestConfidence = %v, want 0.6", def.VaultDigestConfidence)
	}
	_, okConf := store.ThresholdMetaByKey("vault_digest_confidence")
	if !okConf {
		t.Error("threshold key vault_digest_confidence not registered")
	}
	if _, okDays := store.ThresholdMetaByKey("vault_digest_days"); okDays {
		t.Error("threshold key vault_digest_days still registered — dead key removed")
	}
}

func TestVaultDigestDefaultConfidenceApplied(t *testing.T) {
	f := &fakeStore{}
	out, code := run(t, f, []string{"knowledge", "--source", "vault_digest"},
		`{"topic":"demo-vd-default","summary":"synthetic demo digest default confidence","claim":"lesson"}`)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (out: %s)", code, out)
	}
	if len(f.inserted) != 1 {
		t.Fatalf("inserted = %d, want 1", len(f.inserted))
	}
	if got := f.inserted[0]["confidence"]; got != 0.6 {
		t.Errorf("confidence = %v, want 0.6 (vault_digest_confidence default)", got)
	}
}

type usageCountFake struct {
	*fakeStore
	usageCounts [][3]any
}

func (u *usageCountFake) RecordUsageCount(ctx context.Context, kind, source string, count int) error {
	u.usageCounts = append(u.usageCounts, [3]any{kind, source, count})
	return nil
}

func (u *usageCountFake) hasCount(kind string, count int) bool {
	for _, c := range u.usageCounts {
		if c[0] == kind && c[2] == count {
			return true
		}
	}
	return false
}

func TestVaultDigestWriteEmitsUsageCounter(t *testing.T) {
	f := &usageCountFake{fakeStore: &fakeStore{}}
	out, code := run(t, f, []string{"knowledge", "--source", "vault_digest"},
		`{"topic":"demo-vd-counter","summary":"synthetic demo digest counter","confidence":0.7,"claim":"lesson"}`)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (out: %s)", code, out)
	}
	if !f.hasCount("vault_digest_write", 1) {
		t.Fatalf("vault_digest_write not emitted after commit: %v", f.usageCounts)
	}
}

func TestWriteRelationsEmitEchoLink(t *testing.T) {
	f := &usageCountFake{fakeStore: &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "id = ANY($1") && strings.Contains(sql, "FROM knowledge") {
			return [][]any{{int32(2)}}, nil
		}
		return nil, nil
	}}}
	out, code := run(t, f, []string{"knowledge"},
		`{"topic":"demo-echo-link","summary":"synthetic demo echo link","confidence":0.9,"relations":[{"to":2,"relation":"refines"}]}`)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (out: %s)", code, out)
	}
	if !f.hasCount("echo_link", 1) {
		t.Fatalf("echo_link not emitted on relations accrual: %v", f.usageCounts)
	}
	if f.hasCount("vault_digest_write", 1) {
		t.Fatalf("vault_digest_write emitted for non-vault_digest source: %v", f.usageCounts)
	}
}
