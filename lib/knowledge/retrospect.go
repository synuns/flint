package knowledge

import (
	"context"
	"strings"

	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

type RetrospectReport struct {
	Added    int
	Skipped  int
	Rejected int
}

func retrospectGateMissing(rec map[string]any) []string {
	if isRule, _ := IsRuleTypeKnowledge(rec); isRule {
		return ruleEvidenceMissing(rec)
	}
	return nil
}

func retrospectRec(it SourcedItem) map[string]any {
	rec := map[string]any{
		"kind":       "knowledge",
		"topic":      store.SanitizeText(it.Topic),
		"summary":    store.SanitizeText(it.Summary),
		"tags":       []string{"process"},
		"domain":     "main",
		"confidence": 0.5,
		"claim":      strings.ToLower(strings.TrimSpace(it.Claim)),
		"status":     store.StatusPending,
		"origin":     store.SanitizeText("retrospect:" + strings.ToLower(it.Source) + ":" + it.Ref),
	}
	if ref := strings.TrimSpace(it.Ref); ref != "" {
		rec["source_path"] = ref
	}
	return rec
}

func LandRetrospect(ctx context.Context, st wire.Store, items []SourcedItem, budget, minRunes int, commit bool) (RetrospectReport, error) {
	var rep RetrospectReport
	var batch []map[string]any
	seen := map[string]bool{}
	for _, it := range items {
		if rep.Added >= budget {
			break
		}
		rec := retrospectRec(it)
		if len([]rune(rec["summary"].(string))) < minRunes {
			rep.Rejected++
			continue
		}
		rec = EnforceClaimPending(rec)
		if missing := retrospectGateMissing(rec); len(missing) > 0 {
			rep.Rejected++
			continue
		}
		rec = store.Normalize("knowledge", rec)
		rec["content_hash"] = store.ContentHash(store.HashCanonical(rec))
		if h, _ := rec["content_hash"].(string); h != "" {
			if seen[h] {
				rep.Skipped++
				continue
			}
			seen[h] = true
			exists, err := st.ExistsHash(ctx, h)
			if err != nil {
				return rep, err
			}
			if exists {
				rep.Skipped++
				continue
			}
		}
		rep.Added++
		batch = append(batch, rec)
	}
	if commit && len(batch) > 0 {
		if _, err := st.InsertBatch(ctx, batch); err != nil {
			return rep, err
		}
	}
	return rep, nil
}
