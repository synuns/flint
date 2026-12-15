package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/synuns/flint/lib/i18n"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

const retrospectSourcesKey = "retrospect_sources"

var retrospectGitLog = func(ctx context.Context, since string) (string, error) {
	args := []string{"log", "--format=%x1e%H%x1f%as%x1f%s%x1f%b"}
	if since != "" {
		args = append(args, "--since="+since)
	}
	out, err := exec.CommandContext(ctx, "git", args...).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func init() { wire.Register("retrospect", RunRetrospect) }

type retrospectArgs struct {
	source    string
	since     string
	budget    int
	budgetSet bool
	commit    bool
	addSource string
	paths     []string
}

func retrospectUsageErr(stdout io.Writer, format string, a ...any) int {
	fmt.Fprintln(stdout, wire.ErrLine(wire.UsageErrorf(format, a...)))
	return 3
}

func parseRetrospectArgs(args []string) (retrospectArgs, bool, string) {
	ra := retrospectArgs{source: "all"}
	value := func(i int, flag string) (string, bool) {
		if i+1 >= len(args) {
			return "", false
		}
		return args[i+1], true
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--commit":
			ra.commit = true
		case a == "--dry-run", a == "--json":
		case a == "--source":
			v, ok := value(i, a)
			if !ok {
				return ra, false, a
			}
			ra.source = v
			i++
		case a == "--since":
			v, ok := value(i, a)
			if !ok {
				return ra, false, a
			}
			ra.since = v
			i++
		case a == "--budget":
			v, ok := value(i, a)
			if !ok {
				return ra, false, a
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return ra, false, a
			}
			ra.budget = n
			ra.budgetSet = true
			i++
		case a == "--add-source":
			v, ok := value(i, a)
			if !ok {
				return ra, false, a
			}
			ra.addSource = v
			i++
		case strings.HasPrefix(a, "-"):
			return ra, false, a
		default:
			ra.paths = append(ra.paths, a)
		}
	}
	return ra, true, ""
}

func retrospectRegisteredSources(ctx context.Context, st wire.Store) []string {
	v, ok := wire.GetMetaKV(ctx, st, retrospectSourcesKey)
	if !ok {
		return nil
	}
	var out []string
	for _, line := range strings.Split(v, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func retrospectAddSource(ctx context.Context, st wire.Store, path string, stdout io.Writer) int {
	cur, _, err := wire.GetMetaKVErr(ctx, st, retrospectSourcesKey)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	next := cur
	if cur == "" {
		next = path
	} else {
		dup := false
		for _, line := range strings.Split(cur, "\n") {
			if strings.TrimSpace(line) == path {
				dup = true
				break
			}
		}
		if !dup {
			next = cur + "\n" + path
		}
	}
	if err := wire.SetMetaKV(ctx, st, retrospectSourcesKey, next); err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	fmt.Fprintf(stdout, `{"status":"set","key":%q,"value":%q}`+"\n", retrospectSourcesKey, next)
	return 0
}

func retrospectDryStates(ctx context.Context, st wire.Store, items []SourcedItem, budget, minRunes int) ([]string, error) {
	states := make([]string, 0, len(items))
	seen := map[string]bool{}
	added := 0
	for _, it := range items {
		if added >= budget {
			states = append(states, "rejected")
			continue
		}
		rec := retrospectRec(it)
		if len([]rune(rec["summary"].(string))) < minRunes {
			states = append(states, "rejected")
			continue
		}
		rec = EnforceClaimPending(rec)
		if len(retrospectGateMissing(rec)) > 0 {
			states = append(states, "rejected")
			continue
		}
		rec = store.Normalize("knowledge", rec)
		h := store.ContentHash(store.HashCanonical(rec))
		if h != "" {
			if seen[h] {
				states = append(states, "skipped")
				continue
			}
			exists, err := st.ExistsHash(ctx, h)
			if err != nil {
				return nil, err
			}
			if exists {
				states = append(states, "skipped")
				continue
			}
			seen[h] = true
		}
		added++
		states = append(states, "added")
	}
	return states, nil
}

func RunRetrospect(ctx context.Context, st wire.Store, args []string, stdin io.Reader, stdout io.Writer) int {
	if err := st.Ping(ctx); err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	ra, ok, bad := parseRetrospectArgs(args)
	if !ok {
		return retrospectUsageErr(stdout, i18n.T("err.unknown_flag")+" — "+i18n.T("usage.retrospect"), wire.MaskToken(bad))
	}
	if ra.source != "git" && ra.source != "incident" && ra.source != "all" {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "--source", Expect: "git|incident|all"}))
		return 3
	}
	if ra.budgetSet && ra.budget <= 0 {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "--budget", Expect: "a positive integer"}))
		return 3
	}
	if ra.addSource != "" {
		return retrospectAddSource(ctx, st, ra.addSource, stdout)
	}
	collectIncident := ra.source == "incident" || ra.source == "all"
	collectGit := ra.source == "git" || ra.source == "all"
	if !collectIncident && len(ra.paths) > 0 {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "path", Expect: "incident JSONL paths require --source incident|all"}))
		return 3
	}

	paths := ra.paths
	if collectIncident {
		paths = append(paths, retrospectRegisteredSources(ctx, st)...)
	}
	if collectIncident && !collectGit && len(paths) == 0 {
		detail, _ := json.Marshal(i18n.T("err.retrospect_nosource"))
		fmt.Fprintln(stdout, `{"status":"error","reason":"no source","detail":`+string(detail)+`}`)
		return 3
	}

	th, err := wire.LoadThresholds(ctx, st)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	budget := th.RetrospectBudget
	if ra.budgetSet {
		budget = ra.budget
	}
	if budget <= 0 {
		fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "--budget", Expect: "a positive integer (retrospect_budget)"}))
		return 3
	}

	var items []SourcedItem
	if collectIncident {
		for _, p := range paths {
			b, err := os.ReadFile(p)
			if err != nil {
				fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "path", Expect: "readable incident JSONL file: " + err.Error()}))
				return 3
			}
			items = append(items, ParseIncidentLines(b)...)
		}
	}
	if collectGit {
		log, err := retrospectGitLog(ctx, ra.since)
		if err != nil {
			fmt.Fprintln(stdout, wire.ErrLine(&store.SchemaError{Field: "git log", Expect: "readable git history: " + err.Error()}))
			return 3
		}
		items = append(items, ParseGitLog(log)...)
	}

	if ra.commit {
		rep, err := LandRetrospect(ctx, st, items, budget, th.RetrospectMinRunes, true)
		if err != nil {
			fmt.Fprintln(stdout, wire.ErrLine(err))
			return store.MapExit(err)
		}
		fmt.Fprintf(stdout, `{"status":"ok","added":%d,"skipped":%d,"rejected":%d}`+"\n",
			rep.Added, rep.Skipped, rep.Rejected)
		return 0
	}
	states, err := retrospectDryStates(ctx, st, items, budget, th.RetrospectMinRunes)
	if err != nil {
		fmt.Fprintln(stdout, wire.ErrLine(err))
		return store.MapExit(err)
	}
	var wouldAdd, skipped, rejected int
	for i, it := range items {
		switch states[i] {
		case "added":
			wouldAdd++
		case "skipped":
			skipped++
		default:
			rejected++
		}
		rec := retrospectRec(it)
		row, _ := json.Marshal(map[string]any{
			"topic":   rec["topic"],
			"summary": rec["summary"],
			"claim":   rec["claim"],
			"origin":  rec["origin"],
			"state":   states[i],
		})
		fmt.Fprintln(stdout, string(row))
	}
	fmt.Fprintf(stdout, `{"status":"dry-run","would_add":%d,"skipped":%d,"rejected":%d,"next":"run with --commit to apply"}`+"\n",
		wouldAdd, skipped, rejected)
	return 0
}
