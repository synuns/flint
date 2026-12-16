package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/knowledge"
	"github.com/synuns/flint/lib/ops"
	"github.com/synuns/flint/lib/wire"
)

type ConditionLog struct {
	Condition    string
	ResolvedIDs  [][]int64
	MissedIDs    [][]int64
	DupBlocked   int
	VaultRows    int
	Bytes        int
	StaleRecalls int
	DropErr      string
}

type benchWrite struct {
	Topic   string
	Summary string
	Tags    []string
	Domain  string
	Claim   string
}

type benchQuery struct {
	Query   string
	WantIDs []int64
}

type benchDup struct {
	Topic   string
	Summary string
}

type benchInval struct {
	SubjectID int64
	Supersede string
}

type benchCorpus struct {
	Writes   []benchWrite
	Approves []int64
	Queries  []benchQuery
	Dups     []benchDup
	Invals   []benchInval
}

func parseBenchCorpus(corpus string) (benchCorpus, error) {
	var c benchCorpus
	for n, line := range strings.Split(corpus, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			return c, fmt.Errorf("bench: corpus line %d: %w", n+1, err)
		}
		switch m["phase"] {
		case "s1_write":
			w := benchWrite{
				Topic:   fmt.Sprint(m["topic"]),
				Summary: fmt.Sprint(m["summary"]),
				Domain:  fmt.Sprint(m["domain"]),
				Claim:   fmt.Sprint(m["claim"]),
			}
			if tags, ok := m["tags"].([]any); ok {
				for _, t := range tags {
					w.Tags = append(w.Tags, fmt.Sprint(t))
				}
			}
			c.Writes = append(c.Writes, w)
		case "s1_approve":
			id, _ := toInt64(m["id"])
			c.Approves = append(c.Approves, id)
		case "s2_query":
			q := benchQuery{Query: fmt.Sprint(m["query"])}
			if wants, ok := m["want_ids"].([]any); ok {
				for _, w := range wants {
					id, _ := toInt64(w)
					q.WantIDs = append(q.WantIDs, id)
				}
			}
			c.Queries = append(c.Queries, q)
		case "s2_dup":
			c.Dups = append(c.Dups, benchDup{Topic: fmt.Sprint(m["topic"]), Summary: fmt.Sprint(m["summary"])})
		case "s2_invalidate":
			id, _ := toInt64(m["subject_id"])
			c.Invals = append(c.Invals, benchInval{SubjectID: id, Supersede: fmt.Sprint(m["supersede"])})
		default:
			if m["version"] == nil {
				return c, fmt.Errorf("bench: corpus line %d: unknown phase %v", n+1, m["phase"])
			}
		}
	}
	return c, nil
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int32:
		return int64(n), true
	case int:
		return int64(n), true
	}
	return 0, false
}

func benchNormalizeDSN(dsn string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(dsn))
	if err != nil {
		return "", err
	}
	host := u.Hostname()
	if host == "localhost" {
		host = "127.0.0.1"
	}
	port := u.Port()
	if port == "" {
		port = "5432"
	}
	name := strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/")
	return strings.Join([]string{u.Scheme, u.User.String(), host, port, name}, "|"), nil
}

func benchDSNEqual(a, b string) bool {
	na, err := benchNormalizeDSN(a)
	if err != nil {
		return false
	}
	nb, err := benchNormalizeDSN(b)
	if err != nil {
		return false
	}
	return na == nb
}

func runConditions(dsn string, corpus string) ([]ConditionLog, error) {
	if opsDSN := wire.LoadConfigDSN(); opsDSN != "" && benchDSNEqual(dsn, opsDSN) {
		return nil, fmt.Errorf("bench: refusing the operational DSN (config engine_url)")
	}
	c, err := parseBenchCorpus(corpus)
	if err != nil {
		return nil, err
	}
	conds := []struct {
		name string
		run  func(ctx context.Context, st Store, c benchCorpus) (ConditionLog, error)
	}{
		{"flint", benchRunFlint},
		{"naive", benchRunNaive},
		{"none", benchRunNone},
	}
	logs := make([]ConditionLog, 0, len(conds))
	for _, cond := range conds {
		log, err := benchRunCondition(dsn, cond.name, cond.run, c)
		if err != nil {
			return nil, fmt.Errorf("bench: condition %s: %w", cond.name, err)
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func benchConditionDSN(dsn, cond string) (string, string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", "", fmt.Errorf("bench: DSN parse failed: %w", err)
	}
	name := strings.TrimPrefix(u.Path, "/")
	if name == "" {
		return "", "", fmt.Errorf("bench: no database name in DSN")
	}
	dbName := fmt.Sprintf("%s_bench_%s_%d", name, cond, time.Now().UnixNano())
	u.Path = "/" + dbName
	return u.String(), dbName, nil
}

var benchDropDBFn = func(ctx context.Context, adminDSN, dbName string) error {
	pool, err := db.Connect(ctx, adminDSN)
	if err != nil {
		return err
	}
	defer pool.Close()
	_, err = pool.Exec(ctx, `DROP DATABASE IF EXISTS `+pgx.Identifier{dbName}.Sanitize())
	return err
}

func benchRunCondition(dsn, cond string, run func(context.Context, Store, benchCorpus) (ConditionLog, error), c benchCorpus) (log ConditionLog, err error) {
	ctx := context.Background()
	condDSN, dbName, err := benchConditionDSN(dsn, cond)
	if err != nil {
		return log, err
	}
	if err := seedEnsureDBFn(ctx, dsn, dbName); err != nil {
		return log, fmt.Errorf("create database: %w", err)
	}
	defer func() {
		if dErr := benchDropDBFn(ctx, dsn, dbName); dErr != nil {
			log.DropErr = fmt.Sprintf("drop database %s: %v", dbName, dErr)
			fmt.Fprintln(os.Stderr, "bench: "+log.DropErr)
		}
	}()
	st, err := newStore(ctx, condDSN)
	if err != nil {
		return log, err
	}
	defer st.Close()
	log, err = run(ctx, st, c)
	if err != nil {
		return log, err
	}
	log.Condition = cond
	return log, nil
}

func benchWritePayload(topic, summary string, tags []string, domain, claim string) string {
	b, err := json.Marshal(map[string]any{
		"topic":      topic,
		"summary":    summary,
		"tags":       tags,
		"domain":     domain,
		"claim":      claim,
		"confidence": 0.9,
	})
	if err != nil {
		return ""
	}
	return string(b)
}

func benchCallWrite(ctx context.Context, st Store, args []string, payload string) (int, string) {
	var buf strings.Builder
	code := seedWriteFn(ctx, st, args, strings.NewReader(payload+"\n"), &buf)
	return code, buf.String()
}

func benchReadIDs(ctx context.Context, st Store, q string, limit int) ([]int64, error) {
	args := []string{"--json", "--fields", "id"}
	if limit > 0 {
		args = append(args, "--limit", strconv.Itoa(limit))
	}
	args = append(args, q)
	var buf strings.Builder
	code := knowledge.RunRead(ctx, st, args, strings.NewReader(""), &buf)
	if code != 0 {
		return nil, fmt.Errorf("read exit %d: %s", code, strings.TrimSpace(buf.String()))
	}
	var ids []int64
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			return nil, err
		}
		if raw, ok := m["id"]; ok {
			if id, err := strconv.ParseInt(fmt.Sprint(raw), 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
	}
	return ids, nil
}

var benchReadIDsFn = benchReadIDs

func benchResolveWant(want, got []int64) (resolved, missed []int64) {
	gotSet := map[int64]bool{}
	for _, id := range got {
		gotSet[id] = true
	}
	wantSet := map[int64]bool{}
	for _, id := range want {
		wantSet[id] = true
		if gotSet[id] {
			resolved = append(resolved, id)
		} else {
			missed = append(missed, id)
		}
	}
	for _, id := range got {
		if !wantSet[id] {
			missed = append(missed, id)
		}
	}
	return resolved, missed
}

func benchWriteIDByLabel(ctx context.Context, st Store, c benchCorpus) (map[int64]int64, error) {
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT id, topic FROM knowledge WHERE invalid_at IS NULL ORDER BY id`, nil)
	if err != nil {
		return nil, err
	}
	byTopic := map[string]int64{}
	for _, row := range rows {
		if len(row) >= 2 {
			if id, ok := toInt64(row[0]); ok {
				byTopic[fmt.Sprint(row[1])] = id
			}
		}
	}
	labels := map[int64]int64{}
	for i, w := range c.Writes {
		if id, ok := byTopic[w.Topic]; ok {
			labels[int64(i+1)] = id
		}
	}
	return labels, nil
}

func benchRunFlint(ctx context.Context, st Store, c benchCorpus) (ConditionLog, error) {
	log := ConditionLog{}
	for _, w := range c.Writes {
		payload := benchWritePayload(w.Topic, w.Summary, w.Tags, w.Domain, w.Claim)
		code, out := benchCallWrite(ctx, st, []string{"knowledge", "--source", "manual"}, payload)
		if code != 0 {
			return log, fmt.Errorf("write %s: exit %d: %s", w.Topic, code, strings.TrimSpace(out))
		}
	}
	for _, d := range c.Dups {
		var src benchWrite
		for _, w := range c.Writes {
			if w.Topic == d.Topic && w.Summary == d.Summary {
				src = w
			}
		}
		payload := benchWritePayload(d.Topic, d.Summary, src.Tags, src.Domain, src.Claim)
		code, out := benchCallWrite(ctx, st, []string{"knowledge", "--source", "manual"}, payload)
		if code == 0 && strings.Contains(out, `"duplicate"`) {
			log.DupBlocked++
		}
	}
	labels, err := benchWriteIDByLabel(ctx, st, c)
	if err != nil {
		return log, err
	}
	for _, label := range c.Approves {
		id := labels[label]
		if id == 0 {
			return log, fmt.Errorf("approve: no knowledge row for corpus id %d", label)
		}
		claim := ""
		if int(label) <= len(c.Writes) {
			claim = c.Writes[label-1].Claim
		}
		var buf strings.Builder
		if code := knowledge.RunApprove(ctx, st,
			[]string{"--id", strconv.FormatInt(id, 10), "--claim", claim}, strings.NewReader(""), &buf); code != 0 {
			return log, fmt.Errorf("approve %d: exit %d: %s", id, code, strings.TrimSpace(buf.String()))
		}
	}
	if err := benchScoreQueries(ctx, st, c, labels, &log); err != nil {
		return log, err
	}
	if err := benchInvalidate(ctx, st, c, labels, &log); err != nil {
		return log, err
	}
	if err := benchFinish(ctx, st, &log); err != nil {
		return log, err
	}
	return log, nil
}

func benchWantIDs(wantIDs []int64, labels map[int64]int64) []int64 {
	want := make([]int64, 0, len(wantIDs))
	for _, id := range wantIDs {
		if real := labels[id]; real != 0 {
			want = append(want, real)
		} else {
			want = append(want, id)
		}
	}
	return want
}

func benchScoreQueries(ctx context.Context, st Store, c benchCorpus, labels map[int64]int64, log *ConditionLog) error {
	for _, q := range c.Queries {
		got, err := benchReadIDsFn(ctx, st, q.Query, len(q.WantIDs))
		if err != nil {
			return err
		}
		resolved, missed := benchResolveWant(benchWantIDs(q.WantIDs, labels), got)
		log.ResolvedIDs = append(log.ResolvedIDs, resolved)
		log.MissedIDs = append(log.MissedIDs, missed)
	}
	return nil
}

func benchInvalidate(ctx context.Context, st Store, c benchCorpus, labels map[int64]int64, log *ConditionLog) error {
	for _, inv := range c.Invals {
		oldID := labels[inv.SubjectID]
		if oldID == 0 {
			return fmt.Errorf("invalidate: no knowledge row for corpus id %d", inv.SubjectID)
		}
		var subject *benchWrite
		for i := range c.Writes {
			if int64(i+1) == inv.SubjectID {
				subject = &c.Writes[i]
			}
		}
		if subject == nil {
			return fmt.Errorf("invalidate: corpus id %d out of range", inv.SubjectID)
		}
		payload := benchWritePayload(subject.Topic, inv.Supersede, subject.Tags, subject.Domain, subject.Claim)
		code, _ := benchCallWrite(ctx, st, []string{"knowledge", "--source", "manual"}, payload)
		if code != 0 {
			return fmt.Errorf("supersede write: exit %d", code)
		}
		rows, err := wire.QueryOnce(ctx, st,
			`SELECT id FROM knowledge WHERE topic = $1 AND summary = $2`,
			[]any{subject.Topic, inv.Supersede})
		if err != nil {
			return err
		}
		if len(rows) == 0 || len(rows[0]) == 0 {
			return fmt.Errorf("supersede write: row not found")
		}
		newID, _ := toInt64(rows[0][0])
		var buf strings.Builder
		if code := ops.RunMaintain(ctx, st, []string{
			"--supersede", strconv.FormatInt(oldID, 10),
			"--by", strconv.FormatInt(newID, 10),
		}, strings.NewReader(""), &buf); code != 0 {
			return fmt.Errorf("maintain supersede: exit %d: %s", code, strings.TrimSpace(buf.String()))
		}
	}
	return benchStaleRecalls(ctx, st, c, labels, log)
}

func benchStaleRecalls(ctx context.Context, st Store, c benchCorpus, labels map[int64]int64, log *ConditionLog) error {
	for _, inv := range c.Invals {
		subject := labels[inv.SubjectID]
		for _, q := range c.Queries {
			got, err := benchReadIDsFn(ctx, st, q.Query, 0)
			if err != nil {
				return err
			}
			for _, id := range got {
				if id == subject {
					log.StaleRecalls++
					break
				}
			}
		}
	}
	return nil
}

func benchFinish(ctx context.Context, st Store, log *ConditionLog) error {
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT COALESCE(SUM(bytes), 0) FROM read_events`, nil)
	if err != nil {
		return err
	}
	if len(rows) > 0 && len(rows[0]) > 0 {
		if n, ok := toInt64(rows[0][0]); ok {
			log.Bytes = int(n)
		}
	}
	rows, err = wire.QueryOnce(ctx, st,
		`SELECT count(*) FROM knowledge WHERE invalid_at IS NULL`, nil)
	if err != nil {
		return err
	}
	if len(rows) > 0 && len(rows[0]) > 0 {
		if n, ok := toInt64(rows[0][0]); ok {
			log.VaultRows = int(n)
		}
	}
	return nil
}

func benchRunNaive(ctx context.Context, st Store, c benchCorpus) (ConditionLog, error) {
	log := ConditionLog{}
	var recs []map[string]any
	n := 0
	addRow := func(topic, summary string, tags []string, domain, claim string) {
		recs = append(recs, map[string]any{
			"kind":         "knowledge",
			"topic":        topic,
			"summary":      summary,
			"tags":         strings.Join(tags, ","),
			"domain":       domain,
			"claim":        claim,
			"confidence":   0.9,
			"origin":       "bench",
			"status":       "active",
			"content_hash": fmt.Sprintf("bench-naive-%d", n),
		})
		n++
	}
	for _, w := range c.Writes {
		addRow(w.Topic, w.Summary, w.Tags, w.Domain, w.Claim)
	}
	for _, d := range c.Dups {
		addRow(d.Topic, d.Summary, nil, "demo", "")
	}
	ids, err := st.InsertBatch(ctx, recs)
	if err != nil {
		return log, fmt.Errorf("naive insert: %w", err)
	}
	labels := map[int64]int64{}
	for i, id := range ids {
		if i < len(c.Writes) {
			labels[int64(i+1)] = int64(id)
		}
	}
	if err := benchScoreQueriesNaive(ctx, st, c, labels, &log); err != nil {
		return log, err
	}
	if err := benchFinish(ctx, st, &log); err != nil {
		return log, err
	}
	return log, nil
}

func benchScoreQueriesNaive(ctx context.Context, st Store, c benchCorpus, labels map[int64]int64, log *ConditionLog) error {
	for _, q := range c.Queries {
		got, err := benchReadIDsFn(ctx, st, q.Query, len(q.WantIDs))
		if err != nil {
			return err
		}
		resolved, missed := benchResolveWant(benchWantIDs(q.WantIDs, labels), got)
		log.ResolvedIDs = append(log.ResolvedIDs, resolved)
		log.MissedIDs = append(log.MissedIDs, missed)
	}
	return benchStaleRecalls(ctx, st, c, labels, log)
}

func benchRunNone(ctx context.Context, st Store, c benchCorpus) (ConditionLog, error) {
	log := ConditionLog{}
	if err := benchScoreQueries(ctx, st, c, nil, &log); err != nil {
		return log, err
	}
	if err := benchFinish(ctx, st, &log); err != nil {
		return log, err
	}
	return log, nil
}
