package knowledge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/i18n"
	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

var kindColumns = map[string]map[string]bool{
	"knowledge": {"topic": true, "summary": true, "tags": true, "entity": true,
		"domain": true, "confidence": true, "origin": true, "status": true,
		"content_hash": true, "session_id": true, "valid_at": true, "claim": true,

		"conditions": true,

		"source_path": true,

		"payload": true},
	"session": {"ts": true, "agent": true, "summary": true},

	"project": {"name": true, "status": true, "updated": true, "note": true},
}

const rejectedTagPrefix = "rejected tag: "

var RuleEvidenceTagPrefixes = []string{"playbook", "process", "contract", "vol:conditional"}

var RuleEvidenceSummaryPatterns = []string{"if ", "when ", "always ", "never ", "must "}

func IsRuleTypeKnowledge(p map[string]any) (bool, string) {
	if raw, ok := p["tags"].([]any); ok {
		for _, tag := range raw {
			s, _ := tag.(string)
			n := strings.ToLower(strings.TrimSpace(s))
			for _, pre := range RuleEvidenceTagPrefixes {
				if strings.HasPrefix(n, pre) {
					return true, "tag:" + n
				}
			}
		}
	}
	summary, _ := p["summary"].(string)
	for _, s := range strings.FieldsFunc(summary, func(r rune) bool {
		return r == '.' || r == '!' || r == '?' || r == '\n'
	}) {
		low := strings.ToLower(strings.TrimSpace(s))
		for _, pat := range RuleEvidenceSummaryPatterns {
			if strings.HasPrefix(low, pat) {
				return true, "pattern:" + pat
			}
		}
	}
	return false, ""
}

func ruleEvidenceMissing(p map[string]any) []string {
	var missing []string
	hasEvidence := false
	if o, ok := p["origin"].(string); ok && strings.TrimSpace(o) != "" {
		hasEvidence = true
	}
	if sp, ok := p["source_path"].(string); ok && strings.TrimSpace(sp) != "" {
		hasEvidence = true
	}
	if !hasEvidence {
		missing = append(missing, "origin(or source_path)")
	}
	if s, ok := p["status"].(string); !ok || strings.TrimSpace(s) == "" {
		missing = append(missing, "status")
	}
	return missing
}

func printEvidenceGateFailure(w io.Writer, lineNo int, signal string, missing []string) {
	se := &store.SchemaError{Field: "evidence",
		Expect: "origin(or source_path) and status for rule-type knowledge"}
	fmt.Fprintln(w, wire.ErrLine(se))
	fmt.Fprintf(w, "file: stdin:%d\n", lineNo)
	fmt.Fprintf(w, "signal: %s\n", signal)
	fmt.Fprintf(w, "missing: %s\n", strings.Join(missing, ", "))
	fmt.Fprintf(w, "fix: attach origin (or source_path) and status to the rule-type record\n")
}

func checkTierCap(r *writeState, n map[string]any) error {
	origin, _ := n["origin"].(string)
	sp, _ := n["source_path"].(string)
	channel := store.TierChannel(origin, sp)
	conf, _ := n["confidence"].(float64)
	return store.CheckTierCap(r.tierCaps, channel, conf)
}

var sourceRegistry = []string{"hook", "manual", "mcp", "correction", "gap", "vault_digest", "pattern", "curation"}

func sourceList() string { return strings.Join(sourceRegistry, "|") }

var ErrInvalidSource = fmt.Errorf("write: invalid --source (%s)", sourceList())

var validSources = func() map[string]bool {
	m := make(map[string]bool, len(sourceRegistry))
	for _, s := range sourceRegistry {
		m[s] = true
	}
	return m
}()

const defaultSource = "manual"

const sourceHook = "hook"

func DefaultSource() string {
	return defaultSource
}

func SourceVocabulary() []string {
	return append([]string(nil), sourceRegistry...)
}

var readChannelRegistry = []string{"hook", "cli", "mcp"}

var validReadChannels = func() map[string]bool {
	m := make(map[string]bool, len(readChannelRegistry))
	for _, s := range readChannelRegistry {
		m[s] = true
	}
	return m
}()

func ReadChannelVocabulary() []string {
	return append([]string(nil), readChannelRegistry...)
}

func readChannelValid(s string) bool {
	return validReadChannels[s]
}

func readChannelList() string {
	return strings.Join(readChannelRegistry, "|")
}

var originRegistry = []string{"agent", "human"}

var validOrigins = func() map[string]bool {
	m := make(map[string]bool, len(originRegistry))
	for _, s := range originRegistry {
		m[s] = true
	}
	return m
}()

func OriginVocabulary() []string {
	return append([]string(nil), originRegistry...)
}

func originList() string {
	return strings.Join(originRegistry, "|")
}

func correctionTodayCount(ctx context.Context, st wire.Store) int {
	key := "daily:correction_write:" + time.Now().UTC().Format("2006-01-02")
	rows, err := wire.QueryOnce(ctx, st, `SELECT value FROM meta WHERE key = $1`, []any{key})
	if err != nil || len(rows) == 0 || len(rows[0]) == 0 {
		return 0
	}
	n := 0
	if _, err := fmt.Sscan(fmt.Sprint(rows[0][0]), &n); err != nil {
		return 0
	}
	return n
}

func applyCorrectionDefaults(p map[string]any, def float64) {
	if _, ok := p["confidence"]; !ok {
		p["confidence"] = def
	}
	switch tags := p["tags"].(type) {
	case []any:
		for _, t := range tags {
			if s, ok := t.(string); ok && s == "correction" {
				return
			}
		}
		p["tags"] = append(tags, "correction")
	case []string:
		for _, s := range tags {
			if s == "correction" {
				return
			}
		}
		p["tags"] = append(tags, "correction")
	default:
		p["tags"] = []any{"correction"}
	}
}

func applyCorrectionOrigin(p, n map[string]any) {
	if s, _ := p["origin"].(string); s == "" {
		n["origin"] = "correction"
	}
}

func applySourceTag(p map[string]any, tag string) {
	switch tags := p["tags"].(type) {
	case []any:
		for _, t := range tags {
			if s, ok := t.(string); ok && s == tag {
				return
			}
		}
		p["tags"] = append(tags, tag)
	case []string:
		for _, s := range tags {
			if s == tag {
				return
			}
		}
		p["tags"] = append(tags, tag)
	default:
		p["tags"] = []any{tag}
	}
}

func applyVaultDigestDefaults(p map[string]any, def float64) {
	if _, ok := p["confidence"]; !ok {
		p["confidence"] = def
	}
	applySourceTag(p, "vault_digest")
}

type taskHashLookupStore interface {
	LatestOpenTaskHash(ctx context.Context, session string) (string, error)
}

const patternTag = "pattern"

const patternConfidenceCap = 0.79

const patternTopicPrefix = "절차 후보: "

const patternTopicRunes = 40

const patternSummaryFmt = "반복 과업 %d회 — 절차 후보"

func applyPatternDefaults(p map[string]any, def float64) {
	if _, ok := p["confidence"]; !ok {
		p["confidence"] = def
	}
	switch c := p["confidence"].(type) {
	case float64:
		if c > patternConfidenceCap {
			p["confidence"] = patternConfidenceCap
		}
	case int:
		if float64(c) > patternConfidenceCap {
			p["confidence"] = patternConfidenceCap
		}
	}
	switch tags := p["tags"].(type) {
	case []any:
		for _, t := range tags {
			if s, ok := t.(string); ok && s == patternTag {
				return
			}
		}
		p["tags"] = append(tags, patternTag)
	case []string:
		for _, s := range tags {
			if s == patternTag {
				return
			}
		}
		p["tags"] = append(tags, patternTag)
	default:
		p["tags"] = []any{patternTag}
	}
}

func attachPatternTaskHash(ctx context.Context, st wire.Store, p map[string]any, fallbackSession string) {
	if _, ok := p["task_hash"]; ok {
		return
	}
	ts, ok := st.(taskHashLookupStore)
	if !ok {
		return
	}
	session, _ := p["session_label"].(string)
	if session == "" {
		session = fallbackSession
	}
	delete(p, "session_label")
	h, err := ts.LatestOpenTaskHash(ctx, session)
	if err == nil && h != "" {
		p["task_hash"] = h
	}
}

var procedureContractKeys = []string{"trigger", "steps", "guards"}

func validateProcedureContract(rec map[string]any) error {
	if claimString(rec["claim"]) != "procedure" {
		return nil
	}
	if stub, _ := rec["stub"].(bool); stub {
		return nil
	}
	for _, k := range procedureContractKeys {
		if _, ok := rec[k]; !ok {
			return &store.SchemaError{Field: k,
				Expect: "procedure contract requires trigger/steps/guards (stub candidates exempt)"}
		}
	}
	return nil
}

var procedurePayloadKeys = []string{"trigger", "steps", "guards", "stub", "task_hash", "evidence"}

func packProcedurePayload(p map[string]any) {
	pay, _ := p["payload"].(map[string]any)
	if pay == nil {
		pay = map[string]any{}
	}
	moved := false
	for _, k := range procedurePayloadKeys {
		if v, ok := p[k]; ok {
			pay[k] = v
			delete(p, k)
			moved = true
		}
	}
	if moved {
		p["payload"] = pay
	}
}

func patternInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

func patternStrings(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, e := range t {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func LandPatternCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
	task, _ := rec["task"].(string)
	taskHash, _ := rec["task_hash"].(string)
	instances := patternInt(rec["instances"])
	topics := patternStrings(rec["evidence"])
	th := WriteThresholds(ctx, st)
	topic := patternTopicPrefix + render.TruncateRunes(task, patternTopicRunes)
	h := store.ContentHash(store.HashCanonical(map[string]any{
		"topic":      topic,
		"task_hash":  taskHash,
		"confidence": th.PatternConfidence,
	}))
	if meta, exists, err := lookupHash(ctx, st, h); err == nil && exists {
		return meta.ID, nil
	}
	n := store.Normalize("knowledge", map[string]any{
		"topic":      topic,
		"summary":    fmt.Sprintf(patternSummaryFmt, instances),
		"tags":       []any{patternTag},
		"confidence": th.PatternConfidence,
		"claim":      "procedure",
		"payload": map[string]any{
			"claim":     "procedure",
			"stub":      true,
			"task_hash": taskHash,
			"evidence": map[string]any{
				"instances": instances,
				"topics":    topics,
			},
		},
	})
	n["kind"] = "knowledge"
	n["content_hash"] = h
	n["status"] = store.StatusPending
	ids, err := st.InsertBatch(ctx, []map[string]any{n})
	if err != nil {
		return 0, err
	}
	RecordUsage(ctx, st, "write", "")
	if _, err := st.Commit(ctx, "knowledge: pattern candidate (task recurrence)"); err != nil {
		return ids[0], err
	}
	return ids[0], nil
}

const curationTag = "curation"

const curationConfidenceCap = 0.79

const curationTopicPrefix = "캡처 정책: "

const curationSummaryFmt = "무용 클러스터 %d행 — 캡처 정책 후보"

const curationEvidenceCap = 5

func applyCurationDefaults(p map[string]any, def float64) {
	if _, ok := p["confidence"]; !ok {
		p["confidence"] = def
	}
	switch c := p["confidence"].(type) {
	case float64:
		if c > curationConfidenceCap {
			p["confidence"] = curationConfidenceCap
		}
	case int:
		if float64(c) > curationConfidenceCap {
			p["confidence"] = curationConfidenceCap
		}
	}
	switch tags := p["tags"].(type) {
	case []any:
		for _, t := range tags {
			if s, ok := t.(string); ok && s == curationTag {
				return
			}
		}
		p["tags"] = append(tags, curationTag)
	case []string:
		for _, s := range tags {
			if s == curationTag {
				return
			}
		}
		p["tags"] = append(tags, curationTag)
	default:
		p["tags"] = []any{curationTag}
	}
}

func curationInts(v any) []int {
	switch t := v.(type) {
	case []int:
		return t
	case []any:
		out := make([]int, 0, len(t))
		for _, e := range t {
			switch n := e.(type) {
			case int:
				out = append(out, n)
			case float64:
				out = append(out, int(n))
			}
		}
		return out
	}
	return nil
}

func LandCurationCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
	ids, err := LandCurationCandidates(ctx, st, []map[string]any{rec})
	if len(ids) == 0 {
		return 0, err
	}
	return ids[0], err
}

func LandCurationCandidates(ctx context.Context, st wire.Store, recs []map[string]any) ([]int, error) {
	if len(recs) == 0 {
		return nil, nil
	}
	th := WriteThresholds(ctx, st)
	ids := make([]int, len(recs))
	type pending struct {
		n     map[string]any
		index int
	}
	batch := make([]pending, 0, len(recs))
	for i, rec := range recs {
		source, _ := rec["source"].(string)
		claim, _ := rec["claim"].(string)
		count := patternInt(rec["count"])
		proposal, _ := rec["proposal"].(string)
		evidence := curationInts(rec["evidence"])
		if len(evidence) > curationEvidenceCap {
			evidence = evidence[:curationEvidenceCap]
		}
		topic := curationTopicPrefix + source + " " + claim
		axes := map[string]any{"source": source, "claim": claim}
		h := store.ContentHash(store.HashCanonical(map[string]any{
			"topic":      topic,
			"axes":       axes,
			"confidence": th.CurationConfidence,
		}))
		if meta, exists, err := lookupHash(ctx, st, h); err == nil && exists {
			if meta.State == "" || meta.State == store.StatusPending {
				ids[i] = meta.ID
				continue
			}
			h = store.ContentHash(store.HashCanonical(map[string]any{
				"topic":      topic,
				"axes":       axes,
				"confidence": th.CurationConfidence,
				"observed":   time.Now().UTC().Format("2006-01-02"),
			}))
			if reobs, ex2, e2 := lookupHash(ctx, st, h); e2 == nil && ex2 {
				ids[i] = reobs.ID
				continue
			}
		}
		n := store.Normalize("knowledge", map[string]any{
			"topic":      topic,
			"summary":    fmt.Sprintf(curationSummaryFmt, count),
			"tags":       []any{curationTag},
			"confidence": th.CurationConfidence,
			"claim":      "decision",
			"payload": map[string]any{
				"claim":    "decision",
				"axes":     axes,
				"count":    count,
				"evidence": evidence,
				"proposal": proposal,
			},
		})
		n["kind"] = "knowledge"
		n["content_hash"] = h
		n["status"] = store.StatusPending
		batch = append(batch, pending{n: n, index: i})
	}
	if len(batch) == 0 {
		return ids, nil
	}
	rows := make([]map[string]any, 0, len(batch))
	for _, b := range batch {
		rows = append(rows, b.n)
	}
	newIDs, err := st.InsertBatch(ctx, rows)
	if err != nil {
		return ids, err
	}
	for j, b := range batch {
		if j < len(newIDs) {
			ids[b.index] = newIDs[j]
		}
	}
	if cs, ok := st.(UsageCountStore); ok {
		_ = cs.RecordUsageCount(ctx, "write", "curation", len(batch))
	} else {
		for i := 0; i < len(batch); i++ {
			RecordUsage(ctx, st, "write", "curation")
		}
	}
	if _, err := st.Commit(ctx, "knowledge: curation candidate (capture policy)"); err != nil {
		return ids, err
	}
	return ids, nil
}

const curationRefreshSummaryFmt = "무용 클러스터 %d행 — 캡처 정책 후보(최신 관측 %s)"

func RefreshCurationCandidate(ctx context.Context, st wire.Store, id int, count int, lastObserved string) (int64, error) {
	if id <= 0 {
		return 0, nil
	}
	ps, ok := st.(pendingSummaryStore)
	if !ok {
		return 0, nil
	}
	n, err := ps.UpdatePendingSummary(ctx, id, fmt.Sprintf(curationRefreshSummaryFmt, count, lastObserved))
	if err != nil || n == 0 {
		return n, err
	}
	if _, cerr := st.Commit(ctx, "knowledge: curation candidate refresh"); cerr != nil {
		return n, cerr
	}
	return n, nil
}

func LandCurationSubCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
	source, _ := rec["source"].(string)
	claim, _ := rec["claim"].(string)
	subpattern, _ := rec["subpattern"].(string)
	count := patternInt(rec["count"])
	parentID := patternInt(rec["parent_id"])
	topics := patternStrings(rec["topics"])
	evidence := curationInts(rec["evidence"])
	if len(evidence) > curationEvidenceCap {
		evidence = evidence[:curationEvidenceCap]
	}
	th := WriteThresholds(ctx, st)
	topic := curationTopicPrefix + source + " " + claim + " — " + subpattern
	axes := map[string]any{"source": source, "claim": claim}
	h := store.ContentHash(store.HashCanonical(map[string]any{
		"topic":      topic,
		"axes":       axes,
		"subpattern": subpattern,
		"confidence": th.CurationConfidence,
	}))
	if meta, exists, err := lookupHash(ctx, st, h); err == nil && exists {
		return meta.ID, nil
	}
	n := store.Normalize("knowledge", map[string]any{
		"topic":      topic,
		"summary":    fmt.Sprintf(curationSummaryFmt, count),
		"tags":       []any{curationTag},
		"confidence": th.CurationConfidence,
		"claim":      "decision",
		"payload": map[string]any{
			"claim":      "decision",
			"axes":       axes,
			"subpattern": subpattern,
			"topics":     topics,
			"count":      count,
			"evidence":   evidence,
			"parent_id":  parentID,
		},
	})
	n["kind"] = "knowledge"
	n["content_hash"] = h
	n["status"] = store.StatusPending
	ids, err := st.InsertBatch(ctx, []map[string]any{n})
	if err != nil {
		return 0, err
	}
	RecordUsage(ctx, st, "write", "curation")
	if _, err := st.Commit(ctx, "knowledge: curation sub candidate (capture policy)"); err != nil {
		return ids[0], err
	}
	return ids[0], nil
}

const gapCategoryTopicPrefix = "회상 격차: "

const gapCategorySummaryFmt = "회상 격차 질의 %d행 — 문서화·적립 검토 후보"

const GapCategoryQueriesCap = 5

const gapCategoryProposal = "이 주제는 반복 회상 실패 — 문서화·적립 검토"

func LandGapCategoryCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
	anchor, _ := rec["anchor"].(string)
	count := patternInt(rec["count"])
	queries := patternStrings(rec["queries"])
	if len(queries) > GapCategoryQueriesCap {
		queries = queries[:GapCategoryQueriesCap]
	}
	evidence := curationInts(rec["evidence"])
	if len(evidence) > curationEvidenceCap {
		evidence = evidence[:curationEvidenceCap]
	}
	th := WriteThresholds(ctx, st)
	topic := gapCategoryTopicPrefix + anchor
	axes := map[string]any{"kind": "recall-gap", "anchor": anchor}
	h := store.ContentHash(store.HashCanonical(map[string]any{
		"topic":      topic,
		"axes":       axes,
		"confidence": th.CurationConfidence,
	}))
	if meta, exists, err := lookupHash(ctx, st, h); err == nil && exists {
		if meta.State == "" || meta.State == store.StatusPending {
			return meta.ID, nil
		}
		h = store.ContentHash(store.HashCanonical(map[string]any{
			"topic":      topic,
			"axes":       axes,
			"confidence": th.CurationConfidence,
			"observed":   time.Now().UTC().Format("2006-01-02"),
		}))
		if reobs, ex2, e2 := lookupHash(ctx, st, h); e2 == nil && ex2 {
			return reobs.ID, nil
		}
	}
	n := store.Normalize("knowledge", map[string]any{
		"topic":      topic,
		"summary":    fmt.Sprintf(gapCategorySummaryFmt, count),
		"tags":       []any{curationTag},
		"confidence": th.CurationConfidence,
		"claim":      "decision",
		"payload": map[string]any{
			"claim":    "decision",
			"axes":     axes,
			"queries":  queries,
			"count":    count,
			"evidence": evidence,
			"proposal": gapCategoryProposal,
		},
	})
	n["kind"] = "knowledge"
	n["content_hash"] = h
	n["status"] = store.StatusPending
	ids, err := st.InsertBatch(ctx, []map[string]any{n})
	if err != nil {
		return 0, err
	}
	RecordUsage(ctx, st, "write", "curation")
	if _, err := st.Commit(ctx, "knowledge: gap category candidate (recall gap)"); err != nil {
		return ids[0], err
	}
	return ids[0], nil
}

const readTrailTopicPrefix = "탐색 이정표: "

const readTrailSummaryFmt = "동독 세션 %d회 — 탐색 이정표 후보"

const readTrailProposal = "이 지식들은 함께 읽히는 흐름 — 이 과업군의 출발점 후보"

func LandReadTrailCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) {
	a := patternInt(rec["a"])
	b := patternInt(rec["b"])
	topicA, _ := rec["topic_a"].(string)
	topicB, _ := rec["topic_b"].(string)
	sessions := patternInt(rec["sessions"])
	th := WriteThresholds(ctx, st)
	topic := readTrailTopicPrefix + topicA + " · " + topicB
	axes := map[string]any{"kind": "read-trail", "ids": []int{a, b}}
	h := store.ContentHash(store.HashCanonical(map[string]any{
		"topic":      topic,
		"axes":       axes,
		"confidence": th.CurationConfidence,
	}))
	if meta, exists, err := lookupHash(ctx, st, h); err == nil && exists {
		if meta.State == "" || meta.State == store.StatusPending {
			return meta.ID, nil
		}
		h = store.ContentHash(store.HashCanonical(map[string]any{
			"topic":      topic,
			"axes":       axes,
			"confidence": th.CurationConfidence,
			"observed":   time.Now().UTC().Format("2006-01-02"),
		}))
		if reobs, ex2, e2 := lookupHash(ctx, st, h); e2 == nil && ex2 {
			return reobs.ID, nil
		}
	}
	n := store.Normalize("knowledge", map[string]any{
		"topic":      topic,
		"summary":    fmt.Sprintf(readTrailSummaryFmt, sessions),
		"tags":       []any{curationTag},
		"confidence": th.CurationConfidence,
		"claim":      "decision",
		"payload": map[string]any{
			"claim":    "decision",
			"axes":     axes,
			"sessions": sessions,
			"proposal": readTrailProposal,
		},
	})
	n["kind"] = "knowledge"
	n["content_hash"] = h
	n["status"] = store.StatusPending
	ids, err := st.InsertBatch(ctx, []map[string]any{n})
	if err != nil {
		return 0, err
	}
	RecordUsage(ctx, st, "write", "curation")
	if _, err := st.Commit(ctx, "knowledge: read trail candidate (exploration landmark)"); err != nil {
		return ids[0], err
	}
	return ids[0], nil
}

const gapCandidateConfidence = 0.4

const gapCandidateTag = "gap-candidate"

const gapCandidateTopicRunes = 60

const gapCandidateSummaryFmt = "회상 실패 %d회 — 지식 격차 후보"

const gapWriteDailyKind = "gap_write"

type pendingSummaryStore interface {
	UpdatePendingSummary(ctx context.Context, id int, summary string) (int64, error)
}

func gapCandidateHash(normalized string) string {
	topic := db.GapCandidateTopicPrefix + render.TruncateRunes(normalized, gapCandidateTopicRunes)
	n := store.Normalize("knowledge", map[string]any{
		"topic":      topic,
		"tags":       []any{gapCandidateTag},
		"confidence": gapCandidateConfidence,
	})
	return store.ContentHash(store.HashCanonical(n))
}

func gapTodayCount(ctx context.Context, st wire.Store) int {
	key := "daily:" + gapWriteDailyKind + ":" + time.Now().UTC().Format("2006-01-02")
	rows, err := wire.QueryOnce(ctx, st, `SELECT value FROM meta WHERE key = $1`, []any{key})
	if err != nil || len(rows) == 0 || len(rows[0]) == 0 {
		return 0
	}
	n := 0
	if _, err := fmt.Sscan(fmt.Sprint(rows[0][0]), &n); err != nil {
		return 0
	}
	return n
}

func maybeAccrueGapCandidate(ctx context.Context, st wire.Store, sanitizedQuery string, count int64) {
	th := WriteThresholds(ctx, st)
	def := store.DefaultThresholds()
	threshold := th.GapQueryThreshold
	if threshold <= 0 {
		threshold = def.GapQueryThreshold
	}
	if count < int64(threshold) {
		return
	}
	normalized := NormalizeGapQuery(sanitizedQuery)
	topic := db.GapCandidateTopicPrefix + render.TruncateRunes(normalized, gapCandidateTopicRunes)
	summary := fmt.Sprintf(gapCandidateSummaryFmt, count)
	hash := gapCandidateHash(normalized)
	meta, exists, err := lookupHash(ctx, st, hash)
	if err != nil {
		return
	}
	if exists {

		if meta.State == "pending" {
			if ps, ok := st.(pendingSummaryStore); ok {
				if n, err := ps.UpdatePendingSummary(ctx, meta.ID, summary); err == nil && n > 0 {
					if _, cerr := st.Commit(ctx, "knowledge: gap candidate refresh"); cerr != nil {
						fmt.Fprintf(os.Stderr, "[flint] gap candidate refresh commit: %v\n", cerr)
					}
				}
			}
		}
		return
	}
	max := th.GapDailyMax
	if max <= 0 {
		max = def.GapDailyMax
	}
	if gapTodayCount(ctx, st) >= max {
		fmt.Fprintf(os.Stderr, "[flint] gap daily max reached (gap_daily_max=%d) — candidate skipped\n", max)
		return
	}

	rec := store.Normalize("knowledge", map[string]any{
		"topic":      topic,
		"summary":    summary,
		"tags":       []any{gapCandidateTag},
		"confidence": gapCandidateConfidence,
		"origin":     "gap",
	})
	rec["kind"] = "knowledge"
	rec["content_hash"] = hash
	rec["status"] = "pending"
	if _, err := st.InsertBatch(ctx, []map[string]any{rec}); err != nil {
		return
	}
	_ = db.BumpDailyFlatKey(ctx, st, gapWriteDailyKind, time.Now().UTC().Format("2006-01-02"), 1)
	RecordUsage(ctx, st, "write", "gap")
	if _, err := st.Commit(ctx, "knowledge: gap candidate (recall failure)"); err != nil {
		fmt.Fprintf(os.Stderr, "[flint] gap candidate commit: %v\n", err)
	}
}

func ParseSourceFlag(args []string) (string, error) {
	for i := 0; i < len(args); i++ {
		if args[i] != "--source" {
			continue
		}
		if i+1 >= len(args) {
			return "", ErrInvalidSource
		}
		src := args[i+1]
		if !validSources[src] {
			return "", ErrInvalidSource
		}
		return src, nil
	}
	return DefaultSource(), nil
}

type linkSpec struct {
	To       int
	Relation string
}

func parseLinkSpecs(p map[string]any) ([]linkSpec, *store.SchemaError) {
	raw, ok := p["relations"]
	if !ok || raw == nil {
		return nil, nil
	}
	delete(p, "relations")
	arr, ok := raw.([]any)
	if !ok {
		return nil, &store.SchemaError{Field: "relations", Expect: "array of {to,relation}"}
	}
	specs := make([]linkSpec, 0, len(arr))
	rels := make([]string, 0, len(arr))
	for _, e := range arr {
		m, ok := e.(map[string]any)
		if !ok {
			return nil, &store.SchemaError{Field: "relations", Expect: "array of {to,relation}"}
		}
		toF, ok := m["to"].(float64)
		if !ok || toF != math.Trunc(toF) || toF <= 0 {
			return nil, &store.SchemaError{Field: "relations", Expect: "to: positive integer row id"}
		}

		if toF >= 9223372036854775808.0 {
			return nil, &store.SchemaError{Field: "relations", Expect: "to: row id below 2^63"}
		}
		rel, ok := m["relation"].(string)
		if !ok {
			return nil, &store.SchemaError{Field: "relations", Expect: "relation: string"}
		}

		if len(rel) > 64 {
			return nil, &store.SchemaError{Field: "relations", Expect: "relation: at most 64 bytes"}
		}
		n := strings.ToLower(strings.TrimSpace(rel))
		specs = append(specs, linkSpec{To: int(toF), Relation: n})
		rels = append(rels, n)
	}
	for _, w := range store.CheckRelations(rels) {
		return nil, &store.SchemaError{Field: "relations", Expect: w}
	}
	return specs, nil
}

const MaxConditionsRunes = 500

func validateConditions(p map[string]any) *store.SchemaError {
	v, ok := p["conditions"]
	if !ok || v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return &store.SchemaError{Field: "conditions", Expect: "string"}
	}
	return ValidateConditionsString(s)
}

func ValidateConditionsString(s string) *store.SchemaError {
	if r := []rune(s); len(r) > MaxConditionsRunes {
		return &store.SchemaError{Field: "conditions",
			Expect: fmt.Sprintf("at most %d runes", MaxConditionsRunes)}
	}
	return nil
}

var knowledgeKindVocabulary = []string{"preference", "fact"}

var validKnowledgeKinds = map[string]bool{"preference": true, "fact": true}

func KnowledgeKindVocabulary() []string {
	return append([]string(nil), knowledgeKindVocabulary...)
}

const MaxSourcePathRunes = 1024

func parseKnowledgeKind(p map[string]any) (string, *store.SchemaError) {
	raw, ok := p["knowledge_kind"]
	if !ok || raw == nil {
		return "", nil
	}
	delete(p, "knowledge_kind")
	s, ok := raw.(string)
	if !ok {
		return "", &store.SchemaError{Field: "knowledge_kind", Expect: "string"}
	}
	n := strings.ToLower(strings.TrimSpace(s))
	if n == "" {
		return "", nil
	}
	if !validKnowledgeKinds[n] {
		return "", &store.SchemaError{Field: "knowledge_kind",
			Expect: strings.Join(knowledgeKindVocabulary, "|")}
	}
	return n, nil
}

func validateSourcePath(p map[string]any) *store.SchemaError {
	v, ok := p["source_path"]
	if !ok || v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return &store.SchemaError{Field: "source_path", Expect: "string"}
	}
	if r := []rune(s); len(r) > MaxSourcePathRunes {
		return &store.SchemaError{Field: "source_path",
			Expect: fmt.Sprintf("at most %d runes", MaxSourcePathRunes)}
	}
	return nil
}

func precheckLinkTargets(ctx context.Context, st wire.Store, specs []linkSpec) (*store.SchemaError, error) {
	seen := map[int]bool{}
	var tos []int
	for _, s := range specs {
		if !seen[s.To] {
			seen[s.To] = true
			tos = append(tos, s.To)
		}
	}
	if len(tos) == 0 {
		return nil, nil
	}
	existing, err := lookupExistingIDs(ctx, st, tos)
	if err != nil {
		return nil, err
	}
	sort.Ints(tos)
	for _, to := range tos {
		if !existing[to] {
			return &store.SchemaError{Field: "relations",
				Expect: fmt.Sprintf("target row %d missing", to)}, nil
		}
	}
	return nil, nil
}

type LinkAccrualStore interface {
	InsertKnowledgeLink(ctx context.Context, fromID, toID int, relation string) error
}

func insertKnowledgeLinks(ctx context.Context, st wire.Store, fromID int, specs []linkSpec) error {
	if fromID <= 0 || len(specs) == 0 {
		return nil
	}
	ls, ok := st.(LinkAccrualStore)
	if !ok {
		return fmt.Errorf("write: relations accrual unsupported by store")
	}

	for _, s := range specs {
		if s.To == fromID {
			return fmt.Errorf("write: relations accrual refused: self-referencing link (id=%d)", fromID)
		}
	}
	for _, s := range specs {
		if err := ls.InsertKnowledgeLink(ctx, fromID, s.To, s.Relation); err != nil {
			return fmt.Errorf("write: relations accrual failed: %w", err)
		}
	}
	return nil
}

func withRelations(line string, specs []linkSpec) string {
	if len(specs) == 0 {
		return line
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		return line
	}
	arr := make([]any, 0, len(specs))
	for _, s := range specs {
		arr = append(arr, map[string]any{"to": s.To, "relation": s.Relation})
	}
	m["relations"] = arr
	b, err := json.Marshal(m)
	if err != nil {
		return line
	}
	return string(b)
}

type UsageStore interface {
	RecordUsage(ctx context.Context, kind, source string) error
}

type DupIDStore interface {
	DupIDByHash(ctx context.Context, hash string) (int, bool, error)
}

type DupMeta struct {
	ID    int
	Topic string
	State string
}

type DupMetaStore interface {
	DupRowByHash(ctx context.Context, hash string) (DupMeta, bool, error)
}

func lookupHash(ctx context.Context, st wire.Store, hash string) (DupMeta, bool, error) {
	if ms, ok := st.(DupMetaStore); ok {
		return ms.DupRowByHash(ctx, hash)
	}
	if ds, ok := st.(DupIDStore); ok {
		id, exists, err := ds.DupIDByHash(ctx, hash)
		return DupMeta{ID: id}, exists, err
	}
	exists, err := st.ExistsHash(ctx, hash)
	return DupMeta{}, exists, err
}

type UsageCountStore interface {
	RecordUsageCount(ctx context.Context, kind, source string, count int) error
}

func RecordUsage(ctx context.Context, st wire.Store, kind, source string) {
	if us, ok := st.(UsageStore); ok {
		_ = us.RecordUsage(ctx, kind, source)
	}
}

func meteringWriteSource(source string) string {
	if source == "pattern" {
		return ""
	}
	return source
}

func recordUsageKind(ctx context.Context, st wire.Store, kind string, n int) {
	if cs, ok := st.(UsageCountStore); ok {
		_ = cs.RecordUsageCount(ctx, kind, "", n)
		return
	}
	for i := 0; i < n; i++ {
		RecordUsage(ctx, st, kind, "")
	}
}

func WriteThresholds(ctx context.Context, st wire.Store) store.Thresholds {
	th, err := wire.LoadThresholds(ctx, st)
	if err != nil {
		return store.DefaultThresholds()
	}
	return th
}

func scanEcho(ctx context.Context, st wire.Store, n map[string]any, th store.Thresholds) []EchoCandidate {
	SetEchoThresholds(th.EchoTopK, th.EchoMinScore, th.EchoTopicMatch)
	SetEchoScanBounds(th.SuggestScanCap, th.ConflictDupThreshold)
	topic, _ := n["topic"].(string)
	summary, _ := n["summary"].(string)
	cands, err := EchoScan(ctx, st, topic, summary)
	if err != nil {
		return nil
	}
	return cands
}

func withEcho(line string, cands []EchoCandidate) string {
	if len(cands) == 0 {
		return line
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		return line
	}
	arr := make([]any, 0, len(cands))
	for _, c := range cands {
		b, err := json.Marshal(c)
		if err != nil {
			return line
		}
		var cm map[string]any
		if err := json.Unmarshal(b, &cm); err != nil {
			return line
		}
		arr = append(arr, cm)
	}
	m["echo"] = arr
	b, err := json.Marshal(m)
	if err != nil {
		return line
	}
	return string(b)
}

func persistEchoCands(ctx context.Context, st wire.Store, echoID int, cands []EchoCandidate) {
	if echoID <= 0 || len(cands) == 0 {
		return
	}
	rows := make([]db.EchoCandRow, 0, len(cands))
	for _, c := range cands {
		rows = append(rows, db.EchoCandRow{CandidateID: c.ID, Relation: c.Relation, Score: c.Score})
	}
	_ = db.InsertEchoCandidates(ctx, st, echoID, rows)
}

type pendLink struct {
	from int
	spec []linkSpec
}

type writeState struct {
	ctx      context.Context
	st       wire.Store
	stdout   io.Writer
	kind     string
	session  string
	source   string
	payloads []map[string]any
	th       store.Thresholds
	floor    float64
	tierCaps map[string]float64

	recs            []map[string]any
	dropped         map[string]bool
	warnings        []string
	correctionQuota int
	capWarned       bool
	hash            string
	state           string
	dups            int
	dupID           int
	dupTopic        string
	dupState        string
	dupEcho         []EchoCandidate
	echoCands       []EchoCandidate
	seen            map[string]bool
	batched         bool
	suggested       []bool
	stagedN         []map[string]any
	stagedH         []string
	stagedL         [][]linkSpec
	stagedK         []string
	stagedS         []bool
	recLinks        [][]linkSpec
	recKinds        []string
	pendLinks       []pendLink
	dupLinkSpecs    []linkSpec
}

func RunWrite(ctx context.Context, st wire.Store, args []string, stdin io.Reader, stdout io.Writer) int {
	r, code := parseWriteRequest(ctx, st, args, stdin, stdout)
	if r == nil {
		return code
	}
	if code != 0 {
		return code
	}
	if code := r.validateAndDedupe(); code != 0 {
		return code
	}
	if code := r.resolveStaged(); code != 0 {
		return code
	}
	if code := r.precheckLinks(); code != 0 {
		return code
	}
	return r.persist()
}

func parseWriteRequest(ctx context.Context, st wire.Store, args []string, stdin io.Reader, stdout io.Writer) (*writeState, int) {
	for _, a := range args {
		if a == "--help" || a == "-h" {
			fmt.Fprintf(stdout, i18n.T("usage.write")+"\n", sourceList())
			return nil, 0
		}
	}

	res, perr := wire.ParseArgs(args, wire.ArgSpec{
		Flags: []wire.FlagSpec{
			{Name: "--session", Value: true},
			{Name: "--source", Value: true},
		},
		AllowPositional: true,
		DashPositional:  true,
	})
	if perr != nil {
		fmt.Fprintln(stdout, wire.ErrLine(perr))
		return nil, 3
	}
	kind, session := "", res.Value("--session")
	if pos := res.Positional(); len(pos) > 0 {
		kind = pos[0]
	}
	source, err := ParseSourceFlag(args)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return nil, 3
	}

	payloads, err := readPayloads(stdin)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return nil, 3
	}
	if len(payloads) == 0 {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "payload", Expect: "non-empty JSON/JSONL on stdin"}))
		return nil, 3
	}

	if code := enforceWriteMaxRows(ctx, st, stdout, len(payloads)); code != 0 {
		return nil, code
	}

	th := WriteThresholds(ctx, st)
	r := &writeState{
		ctx: ctx, st: st, stdout: stdout,
		kind: kind, session: session, source: source,
		payloads: payloads, th: th, floor: th.ConfFloor,
		tierCaps: store.DefaultTierCaps(),
		recs:     make([]map[string]any, 0, len(payloads)), dropped: map[string]bool{},
		seen: map[string]bool{}, batched: len(payloads) > 1,
		suggested: make([]bool, len(payloads)),
		state:     "active", correctionQuota: -1,
	}

	if rows, err := wire.QueryOnce(ctx, st,
		`SELECT key, value FROM meta WHERE key IN ('vocab_tags','vocab_domains','tier_cap_manual','tier_cap_hook','tier_cap_import')`, nil); err == nil {
		var tags, domains []string
		kv := make([][2]any, 0, len(rows))
		for _, r2 := range rows {
			if len(r2) != 2 {
				continue
			}
			key := fmt.Sprint(r2[0])
			if key == "vocab_tags" || key == "vocab_domains" {
				vals := strings.Split(fmt.Sprint(r2[1]), ",")
				if key == "vocab_tags" {
					tags = vals
				} else {
					domains = vals
				}
				continue
			}
			kv = append(kv, [2]any{r2[0], r2[1]})
		}
		store.SetVocabExtras(tags, domains)
		r.tierCaps = store.ParseTierCaps(kv)
	}

	if source == "correction" && kind == "knowledge" {
		r.correctionQuota = th.CorrectionDailyMax - correctionTodayCount(ctx, st)
		if r.correctionQuota < 0 {
			r.correctionQuota = 0
		}
	}
	return r, 0
}

func (r *writeState) finalizeRec(n map[string]any, specs []linkSpec, kval string, suggested bool) {
	if r.correctionQuota == 0 {
		if !r.capWarned {
			r.warnings = append(r.warnings, fmt.Sprintf(
				"correction daily max reached (correction_daily_max=%d) — line skipped", r.th.CorrectionDailyMax))
			r.capWarned = true
		}
		return
	}
	if r.correctionQuota > 0 {
		r.correctionQuota--
	}
	n["kind"] = r.kind
	if suggested || EnforceClaimPending(n)["status"] == "pending" {
		n["status"] = store.StatusPending
		if r.state != "pending" {
			r.state = "pending"
		}
	}
	for k := range n {
		if !kindColumns[r.kind][k] && k != "kind" {
			delete(n, k)
			r.dropped[k] = true
		}
	}
	r.recs = append(r.recs, n)
	r.recLinks = append(r.recLinks, specs)
	r.recKinds = append(r.recKinds, kval)
}

func writeFloorsGate(topic string, summary string, th store.Thresholds) *store.SchemaError {
	if utf8.RuneCountInString(topic) < th.WriteMinTopicRunes {
		return &store.SchemaError{Field: "topic",
			Expect: fmt.Sprintf("at least %d runes", th.WriteMinTopicRunes)}
	}
	if utf8.RuneCountInString(summary) < th.WriteMinSummaryRunes {
		return &store.SchemaError{Field: "summary",
			Expect: fmt.Sprintf("at least %d runes", th.WriteMinSummaryRunes)}
	}
	return nil
}

func (r *writeState) validateFloors() int {
	if r.kind != "knowledge" {
		return 0
	}
	for _, p := range r.payloads {
		topic, _ := p["topic"].(string)
		summary, _ := p["summary"].(string)
		if se := writeFloorsGate(topic, summary, r.th); se != nil {
			fmt.Fprintln(r.stdout, wire.ErrLine(se))
			return 3
		}
	}
	return 0
}

func (r *writeState) validateAndDedupe() int {
	if code := r.validateFloors(); code != 0 {
		return code
	}
	for i, p := range r.payloads {

		if r.source == "correction" && r.kind == "knowledge" {
			applyCorrectionDefaults(p, r.th.CorrectionConfidence)
		}

		if r.source == "vault_digest" && r.kind == "knowledge" {
			applyVaultDigestDefaults(p, r.th.VaultDigestConfidence)
		}

		if r.source == sourceHook && r.kind == "knowledge" {
			applySourceTag(p, sourceHook)
		}

		if r.source == "mcp" && r.kind == "knowledge" {
			applySourceTag(p, "mcp")
		}

		if r.source == "pattern" && r.kind == "knowledge" {
			applyPatternDefaults(p, r.th.PatternConfidence)
			attachPatternTaskHash(r.ctx, r.st, p, r.session)
			if !validClaims[normalizeClaim(claimString(p["claim"]))] {
				if c := normalizeClaim(suggestClaimFn(claimString(p["topic"]), claimString(p["summary"]))); c != "" {
					p["claim"] = c
					r.suggested[i] = true
				}
			}
		}

		if r.source == "curation" && r.kind == "knowledge" {
			applyCurationDefaults(p, r.th.CurationConfidence)
		}

		if se := validateFieldBytes(p); se != nil {
			fmt.Fprintln(r.stdout, wire.ErrLine(se))
			return 3
		}
		if se := store.Validate(r.kind, p); se != nil {
			fmt.Fprintln(r.stdout, wire.ErrLine(se))
			return 3
		}

		var specs []linkSpec

		kval := ""
		if r.kind == "knowledge" {
			var lse *store.SchemaError
			specs, lse = parseLinkSpecs(p)
			if lse != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(lse))
				return 3
			}

			if cse := validateConditions(p); cse != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(cse))
				return 3
			}

			var kse *store.SchemaError
			kval, kse = parseKnowledgeKind(p)
			if kse != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(kse))
				return 3
			}
			if r.source == "pattern" {
				if perr := validateProcedureContract(p); perr != nil {
					fmt.Fprintln(r.stdout, wire.ErrLine(perr))
					return 3
				}
			}
			if claimString(p["claim"]) == "procedure" {
				packProcedurePayload(p)
			}
			if sse := validateSourcePath(p); sse != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(sse))
				return 3
			}
			if isRule, sig := IsRuleTypeKnowledge(p); isRule {
				if missing := ruleEvidenceMissing(p); len(missing) > 0 {
					printEvidenceGateFailure(r.stdout, i+1, sig, missing)
					return 3
				}
			}
		}

		r.warnings = append(r.warnings, SanitizePayload(p)...)

		if r.kind == "knowledge" {
			if sp, ok := p["source_path"].(string); ok && strings.TrimSpace(sp) == "" {
				delete(p, "source_path")
			}
		}
		n := store.Normalize(r.kind, p)
		if r.kind == "knowledge" {

			if cse := rejectSessionSummaryCopyForWrite(r.ctx, r.st, claimString(n["summary"]), r.session); cse != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(cse))
				return 3
			}

			if ce := normalizeWriteClaim(n); ce != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(ce))
				return 3
			}

			if raw, ok := p["tags"].([]any); ok {
				tags := make([]string, 0, len(raw))
				for _, tag := range raw {
					if s, ok := tag.(string); ok {
						tags = append(tags, s)
					}
				}
				domain, _ := n["domain"].(string)
				for _, w := range store.CheckVocabulary(tags, domain) {
					if strings.HasPrefix(w, rejectedTagPrefix) {
						fmt.Fprintln(r.stdout, wire.ErrLine(&store.SchemaError{Field: "tags", Expect: w}))
						return 3
					}
					r.warnings = append(r.warnings, w)
				}
			}

			h := store.ContentHash(store.HashCanonical(n))

			if r.source == "correction" {
				applyCorrectionOrigin(p, n)
			}
			if r.seen[h] {
				r.dups++
				continue
			}
			r.seen[h] = true
			if r.batched {

				n["content_hash"] = h
				r.stagedN = append(r.stagedN, n)
				r.stagedH = append(r.stagedH, h)
				r.stagedL = append(r.stagedL, specs)
				r.stagedK = append(r.stagedK, kval)
				r.stagedS = append(r.stagedS, r.suggested[i])
				continue
			}
			existsMeta, exists, err := lookupHash(r.ctx, r.st, h)
			if err != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(err))
				return store.MapExit(err)
			}
			if exists {
				r.dups++
				if len(r.payloads) == 1 {
					r.dupID = existsMeta.ID
					r.dupTopic, r.dupState = existsMeta.Topic, existsMeta.State

					r.dupEcho = scanEcho(r.ctx, r.st, n, r.th)
				}

				if len(specs) > 0 {
					r.pendLinks = append(r.pendLinks, pendLink{from: existsMeta.ID, spec: specs})
					if len(r.payloads) == 1 {
						r.dupLinkSpecs = append(r.dupLinkSpecs, specs...)
					}
				}
				continue
			}
			conf, _ := n["confidence"].(float64)

			if te := checkTierCap(r, n); te != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(te))
				return 3
			}
			r.echoCands = scanEcho(r.ctx, r.st, n, r.th)
			r.state = store.Classify(r.kind, conf, r.floor)
			n["content_hash"] = h
			n["status"] = r.state
			r.hash = h
			r.markDerivative(n)
		}
		if r.kind == "project" {

			name, _ := n["name"].(string)
			if r.seen["project:"+name] {
				r.dups++
				continue
			}
			r.seen["project:"+name] = true
			exists, err := r.st.ExistsProject(r.ctx, name)
			if err != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(err))
				return store.MapExit(err)
			}
			if exists {
				r.dups++
				continue
			}
		}
		n["kind"] = r.kind
		r.finalizeRec(n, specs, kval, r.suggested[i])
	}
	return 0
}

func (r *writeState) resolveStaged() int {
	if len(r.stagedH) > 0 {
		existing, err := lookupHashBatch(r.ctx, r.st, r.stagedH)
		if err != nil {
			fmt.Fprintln(r.stdout, wire.ErrLine(err))
			return store.MapExit(err)
		}
		for i, n := range r.stagedN {
			if meta, dup := existing[r.stagedH[i]]; dup {
				r.dups++
				if len(r.stagedL[i]) > 0 {

					r.pendLinks = append(r.pendLinks, pendLink{from: meta.ID, spec: r.stagedL[i]})
				}
				continue
			}
			conf, _ := n["confidence"].(float64)
			if te := checkTierCap(r, n); te != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(te))
				return 3
			}
			r.state = store.Classify(r.kind, conf, r.floor)
			n["status"] = r.state
			r.hash = r.stagedH[i]
			r.markDerivative(n)
			r.finalizeRec(n, r.stagedL[i], r.stagedK[i], r.stagedS[i])
		}
	}
	return 0
}

func (r *writeState) precheckLinks() int {
	var allSpecs []linkSpec
	for _, s := range r.recLinks {
		allSpecs = append(allSpecs, s...)
	}

	for _, pl := range r.pendLinks {
		for _, s := range pl.spec {
			if s.To == pl.from {
				fmt.Fprintln(r.stdout, wire.ErrLine(&store.SchemaError{Field: "relations",
					Expect: fmt.Sprintf("self-referencing link refused (id=%d)", pl.from)}))
				return 3
			}
		}
		allSpecs = append(allSpecs, pl.spec...)
	}
	se, perr := precheckLinkTargets(r.ctx, r.st, allSpecs)
	if se != nil {
		fmt.Fprintln(r.stdout, wire.ErrLine(se))
		return 3
	}
	if perr != nil {
		fmt.Fprintln(r.stdout, wire.ErrLine(perr))
		return store.MapExit(perr)
	}
	return 0
}

func (r *writeState) flushDupLinks(ownCommit bool) int {
	accrued := false
	for _, pl := range r.pendLinks {
		if err := insertKnowledgeLinks(r.ctx, r.st, pl.from, pl.spec); err != nil {
			fmt.Fprintln(r.stdout, wire.ErrLine(err))
			return store.MapExit(err)
		}
		if len(pl.spec) > 0 {
			recordUsageKind(r.ctx, r.st, "echo_link", len(pl.spec))
		}
		accrued = true
	}
	if accrued && ownCommit {
		if _, err := r.st.Commit(r.ctx, "knowledge: relations accrual (duplicate resend)"); err != nil {
			fmt.Fprintln(r.stdout, wire.ErrLine(err))
			return store.MapExit(err)
		}
	}
	return 0
}

func (r *writeState) emitDuplicate() int {

	persistEchoCands(r.ctx, r.st, r.dupID, r.dupEcho)
	if code := r.flushDupLinks(true); code != 0 {
		return code
	}
	RecordUsage(r.ctx, r.st, "write", meteringWriteSource(r.source))
	RecordDups(r.ctx, r.st, r.source, r.dups)
	out := store.DuplicateMetaJSON(r.dupID, r.dupTopic, r.dupState)
	out = withRelations(out, r.dupLinkSpecs)
	if len(r.dropped) > 0 || len(r.warnings) > 0 {
		out = withWarnings(out, r.dropped, r.warnings)
	}
	fmt.Fprintln(r.stdout, out)
	return 0
}

func (r *writeState) persist() int {
	if len(r.recs) == 0 {
		return r.emitDuplicate()
	}
	ids, err := r.st.InsertBatch(r.ctx, r.recs)
	if err != nil {
		if !errors.Is(err, store.ErrDuplicate) {
			fmt.Fprintln(r.stdout, wire.ErrLine(err))
			return store.MapExit(err)
		}

		survive := make([]map[string]any, 0, len(r.recs))
		surviveLinks := make([][]linkSpec, 0, len(r.recLinks))
		surviveKinds := make([]string, 0, len(r.recKinds))
		for i, rec := range r.recs {
			specs := r.recLinks[i]
			kval := ""
			if i < len(r.recKinds) {
				kval = r.recKinds[i]
			}
			if rec["kind"] == "project" {

				name, _ := rec["name"].(string)
				exists, err2 := r.st.ExistsProject(r.ctx, name)
				if err2 != nil {
					fmt.Fprintln(r.stdout, wire.ErrLine(err2))
					return store.MapExit(err2)
				}
				if exists {
					r.dups++
					continue
				}
				survive = append(survive, rec)
				surviveLinks = append(surviveLinks, specs)
				surviveKinds = append(surviveKinds, kval)
				continue
			}
			h, _ := rec["content_hash"].(string)
			if h == "" {
				survive = append(survive, rec)
				surviveLinks = append(surviveLinks, specs)
				surviveKinds = append(surviveKinds, kval)
				continue
			}
			existsMeta, exists, err2 := lookupHash(r.ctx, r.st, h)
			if err2 != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(err2))
				return store.MapExit(err2)
			}
			if exists {
				r.dups++
				if len(r.payloads) == 1 {
					r.dupID = existsMeta.ID
					r.dupTopic, r.dupState = existsMeta.Topic, existsMeta.State

					r.dupEcho = r.echoCands
				}
				if len(specs) > 0 {

					r.pendLinks = append(r.pendLinks, pendLink{from: existsMeta.ID, spec: specs})
				}
				continue
			}
			survive = append(survive, rec)
			surviveLinks = append(surviveLinks, specs)
			surviveKinds = append(surviveKinds, kval)
		}
		if len(survive) == 0 {

			return r.emitDuplicate()
		}
		ids, err = r.st.InsertBatch(r.ctx, survive)
		if err != nil {
			if errors.Is(err, store.ErrDuplicate) {

				err = fmt.Errorf("write: batch conflict after dedup recheck: %v", err)
			}
			fmt.Fprintln(r.stdout, wire.ErrLine(err))
			return store.MapExit(err)
		}
		r.recs = survive
		r.recLinks = surviveLinks
		r.recKinds = surviveKinds
	}

	if len(r.recLinks) > 0 {
		for i, specs := range r.recLinks {
			if i >= len(ids) {
				break
			}
			if err := insertKnowledgeLinks(r.ctx, r.st, ids[i], specs); err != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(err))
				return store.MapExit(err)
			}
			if len(specs) > 0 {
				recordUsageKind(r.ctx, r.st, "echo_link", len(specs))
			}
		}
	}

	if code := r.flushDupLinks(false); code != 0 {
		return code
	}

	if r.kind == "knowledge" && len(ids) > 0 {
		byKind := map[string][]int{}
		for i := range r.recs {
			if i >= len(ids) || i >= len(r.recKinds) {
				break
			}
			if r.recKinds[i] == "" {
				continue
			}
			byKind[r.recKinds[i]] = append(byKind[r.recKinds[i]], ids[i])
		}
		for _, kv := range knowledgeKindVocabulary {
			group := byKind[kv]
			if len(group) == 0 {
				continue
			}
			if err := db.StampKnowledgeKind(r.ctx, r.st, group, kv); err != nil {
				fmt.Fprintln(r.stdout, wire.ErrLine(err))
				return store.MapExit(err)
			}
		}
	}

	if len(r.payloads) == 1 && r.kind == "knowledge" && len(ids) > 0 {
		persistEchoCands(r.ctx, r.st, ids[0], r.echoCands)
	}

	return r.render(ids)
}

func (r *writeState) render(ids []int) int {
	subject := r.recs[0]["name"]
	if subject == nil {
		subject = r.recs[0]["summary"]
	}
	msg := fmt.Sprintf("%s: %v", r.kind, subject)
	if r.session != "" {
		msg += fmt.Sprintf(" [session:%s]", r.session)
	}
	commitHash, err := r.st.Commit(r.ctx, msg)
	if err != nil {
		fmt.Fprintln(r.stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	var out string
	if len(r.payloads) == 1 {

		id := 0
		if len(ids) > 0 {
			id = ids[0]
		}
		out = store.OutputJSON("committed", r.hash, r.state, id)
		out = withEcho(out, r.echoCands)
	} else {

		out = store.MultiCommitOutput(len(r.recs), r.dups, commitHash)
	}
	if len(r.dropped) > 0 || len(r.warnings) > 0 {
		out = withWarnings(out, r.dropped, r.warnings)
	}
	RecordUsage(r.ctx, r.st, "write", meteringWriteSource(r.source))
	RecordDups(r.ctx, r.st, r.source, r.dups)
	if r.source == "vault_digest" {
		recordUsageKind(r.ctx, r.st, "vault_digest_write", len(r.recs))
	}

	if r.source == "correction" && r.kind == "knowledge" && len(r.recs) > 0 {
		_ = db.BumpDailyFlatKey(r.ctx, r.st, "correction_write", time.Now().UTC().Format("2006-01-02"), len(r.recs))

		nPref, nFact := 0, 0
		for i := range r.recs {
			if i >= len(r.recKinds) {
				break
			}
			switch r.recKinds[i] {
			case "preference":
				nPref++
			case "fact":
				nFact++
			}
		}
		BumpCurationCounter(r.ctx, r.st, "correction_preference", nPref)
		BumpCurationCounter(r.ctx, r.st, "correction_fact", nFact)
	}
	fmt.Fprintln(r.stdout, out)

	if PersistScanStatsFn != nil {
		PersistScanStatsFn(r.ctx, r.st)
	}
	return 0
}

func RecordDups(ctx context.Context, st wire.Store, source string, n int) {
	if n <= 0 {
		return
	}
	if cs, ok := st.(UsageCountStore); ok {
		_ = cs.RecordUsageCount(ctx, "dup", "", n)
		_ = cs.RecordUsageCount(ctx, "dup_"+source, "", n)
		return
	}
	for i := 0; i < n; i++ {
		RecordUsage(ctx, st, "dup", "")
		RecordUsage(ctx, st, "dup_"+source, "")
	}
}

var sanitizeFields = []string{"topic", "summary", "entity", "agent", "name", "session_id", "conditions", "source_path"}

func SanitizePayload(p map[string]any) []string {
	var warns []string

	for _, f := range sanitizeFields {
		s, ok := p[f].(string)
		if !ok {
			continue
		}
		clean := store.SanitizeText(s)
		if clean != s {
			p[f] = clean
		}
		for _, name := range store.ScanSecrets(clean) {
			warns = append(warns, "possible secret: "+name)
		}
	}
	for _, f := range []string{"domain", "origin"} {
		s, ok := p[f].(string)
		if !ok {
			continue
		}
		clean := store.SanitizeText(s)
		if clean != s {
			p[f] = clean
		}
		for _, name := range store.ScanSecrets(clean) {
			warns = append(warns, "possible secret: "+name)
		}
	}
	sanitizeTagElems := func(raw []string) {
		for i, s := range raw {
			clean := store.SanitizeText(s)
			if clean != s {
				raw[i] = clean
			}
			for _, name := range store.ScanSecrets(clean) {
				warns = append(warns, "possible secret: "+name)
			}
		}
	}
	if raw, ok := p["tags"].([]any); ok {
		for i, t := range raw {
			s, ok := t.(string)
			if !ok {
				continue
			}
			clean := store.SanitizeText(s)
			if clean != s {
				raw[i] = clean
			}
			for _, name := range store.ScanSecrets(clean) {
				warns = append(warns, "possible secret: "+name)
			}
		}
	}

	if raw, ok := p["tags"].([]string); ok {
		sanitizeTagElems(raw)
	}
	return warns
}

func withWarnings(line string, dropped map[string]bool, secretWarns []string) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		return line
	}
	w := append([]string{}, secretWarns...)
	if len(dropped) > 0 {
		keys := make([]string, 0, len(dropped))
		for k := range dropped {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		w = append(w, "dropped keys: "+strings.Join(keys, ","))
	}
	m["warnings"] = w
	b, err := json.Marshal(m)
	if err != nil {
		return line
	}
	return string(b)
}

const maxPayloadFieldBytes = compactMaxBytes

func validateFieldBytes(p map[string]any) *store.SchemaError {
	for k, v := range p {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if len(s) > maxPayloadFieldBytes {
			return &store.SchemaError{
				Field:  k,
				Expect: fmt.Sprintf("field bytes <= %d", maxPayloadFieldBytes),
			}
		}
	}
	return nil
}

func enforceWriteMaxRows(ctx context.Context, st wire.Store, stdout io.Writer, count int) int {
	max := importMaxRowsLimit(ctx, st)
	if count <= max {
		return 0
	}
	b, err := json.Marshal(map[string]any{
		"error": fmt.Sprintf("write row limit exceeded (export_import_max_rows=%d)", max),
		"max":   max,
		"count": count,
	})
	if err != nil {
		b = []byte(fmt.Sprintf(`{"error":"write row limit exceeded","max":%d,"count":%d}`, max, count))
	}
	fmt.Fprintln(stdout, string(b))
	return 3
}

func readPayloads(stdin io.Reader) ([]map[string]any, error) {
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, stdin); err != nil {
		return nil, &store.SchemaError{Field: "stdin", Expect: "readable"}
	}
	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	var out []map[string]any
	for _, line := range lines {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var p map[string]any
		if err := json.Unmarshal(line, &p); err != nil {
			return nil, &store.SchemaError{Field: "payload", Expect: "valid JSON object per line"}
		}
		out = append(out, p)
	}
	return out, nil
}
