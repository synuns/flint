package knowledge

import (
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
	if def.VaultDigestDays != -1 {
		t.Errorf("VaultDigestDays = %v, want -1", def.VaultDigestDays)
	}
	_, okConf := store.ThresholdMetaByKey("vault_digest_confidence")
	if !okConf {
		t.Error("threshold key vault_digest_confidence not registered")
	}
	_, okDays := store.ThresholdMetaByKey("vault_digest_days")
	if !okDays {
		t.Error("threshold key vault_digest_days not registered")
	}
}
