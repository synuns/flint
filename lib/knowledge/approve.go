package knowledge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/i18n"
	"github.com/synuns/flint/lib/render"
	"github.com/synuns/flint/lib/store"
	"github.com/synuns/flint/lib/wire"
)

type approveStore interface {
	Approve(ctx context.Context, id int, claim string) error
}

var ApproveFn = func(ctx context.Context, id int) error {
	return errors.New("approve: injected store does not implement Approve")
}

var quoteJSON = wire.QuoteJSON

var curationCounterKinds = func() map[string]bool {
	m := map[string]bool{}
	for _, k := range db.MeteringKinds("curation") {
		m[k] = true
	}
	return m
}()

func BumpCurationCounter(ctx context.Context, st wire.Store, kind string, n int) {
	if st == nil || n <= 0 || !curationCounterKinds[kind] {
		return
	}
	_ = db.BumpDailyFlatKey(ctx, st, kind, time.Now().UTC().Format("2006-01-02"), n)
}

func approveUsageErr(format string, a ...any) error {
	return wire.UsageErrorf(format+" — "+i18n.T("usage.approve"), a...)
}

func RunApprove(ctx context.Context, st wire.Store, args []string, stdin io.Reader, stdout io.Writer) int {
	id := -1
	supersede := -1
	claimFlag := ""
	basisFlag := ""
	var bulkIDs []int
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--claim":
			flag := args[i]
			i++
			if i >= len(args) {
				fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("%s requires a value", flag)))
				return 3
			}
			claimFlag = args[i]
		case "--basis":
			flag := args[i]
			i++
			if i >= len(args) {
				fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("%s requires a value", flag)))
				return 3
			}
			basisFlag = args[i]
		case "--ids":
			flag := args[i]
			i++
			if i >= len(args) {
				fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("%s requires a value", flag)))
				return 3
			}
			for _, part := range strings.Split(args[i], ",") {
				n, err := strconv.Atoi(part)
				if err != nil || n < 1 {
					fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("%s: invalid id %q", flag, part)))
					return 3
				}
				bulkIDs = append(bulkIDs, n)
			}
		case "--id", "--supersede":
			flag := args[i]
			i++
			if i >= len(args) {
				fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("%s requires a number", flag)))
				return 3
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("%s: invalid id %q", flag, args[i])))
				return 3
			}
			if flag == "--id" {
				id = n
			} else {
				supersede = n
			}
		default:
			fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("unknown flag: %s", wire.MaskToken(args[i]))))
			return 3
		}
	}
	basis := sanitizeBasis(basisFlag)
	if basisFlag != "" {
		if basis == "" {
			fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("--basis requires a value")))
			return 3
		}
		if len(bulkIDs) > 0 {
			fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("--basis cannot combine with --ids")))
			return 3
		}
		if normalizeClaim(claimFlag) == "" {
			fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("--basis requires --claim")))
			return 3
		}
	}
	if len(bulkIDs) > 0 {
		if id >= 1 || supersede >= 1 {
			fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("--ids cannot combine with --id/--supersede")))
			return 3
		}
		return runApproveBulk(ctx, st, bulkIDs, claimFlag, stdout)
	}
	if id < 1 {
		fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("approve requires --id")))
		return 3
	}
	if supersede == id {
		fmt.Fprintln(stdout, wire.ErrLine(approveUsageErr("--supersede must differ from --id")))
		return 3
	}

	if approveRowIsStub(ctx, st, id) {
		fmt.Fprintln(stdout, `{"error":"stub_procedure","id":`+strconv.Itoa(id)+`}`)
		return 3
	}
	pre, preFound := approveRowStatus(ctx, st, id)
	_, err := ApproveWithClaim(ctx, st, id, claimFlag)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			BumpCurationCounter(ctx, st, "approve_not_found", 1)
			fmt.Fprintln(stdout, `{"error":"not_found","id":`+strconv.Itoa(id)+`}`)
			return 1
		}
		fmt.Fprintln(stdout, wire.ErrLine(err))
		var ue *wire.UsageError
		if errors.As(err, &ue) {
			return 3
		}
		return store.MapExit(err)
	}
	if preFound && pre.status == store.StatusActive {
		if c := normalizeClaim(claimFlag); c != "" && c != normalizeClaim(pre.claim) {
			commitApproveBasis(ctx, st, id, normalizeClaim(pre.claim), c, basis)
			fmt.Fprintln(stdout, `{"status":"reclassified","id":`+strconv.Itoa(id)+
				`,"claim":`+quoteJSON(c)+`}`)
			return 0
		}
		fmt.Fprintln(stdout, `{"status":"noop","id":`+strconv.Itoa(id)+`}`)
		return 0
	}
	BumpCurationCounter(ctx, st, "approve_done", 1)
	commitApproveBasis(ctx, st, id, normalizeClaim(pre.claim), normalizeClaim(claimFlag), basis)

	bumpApproveOriginCounter(ctx, st, id)

	if supersede > 0 {
		if st == nil {
			fmt.Fprintln(stdout, wire.ErrLine(fmt.Errorf("--supersede requires store")))
			return 1
		}
		if serr := supersedeAfterApprove(ctx, st, supersede, id); serr != nil {
			BumpCurationCounter(ctx, st, "approve_supersede_err", 1)
			fmt.Fprintln(stdout, `{"status":"approved","id":`+strconv.Itoa(id)+
				`,"supersede_error":`+quoteJSON(serr.Error())+`}`)
			return 1
		}
		fmt.Fprintln(stdout, `{"status":"approved","id":`+strconv.Itoa(id)+
			`,"superseded":`+strconv.Itoa(supersede)+`}`)
		return 0
	}

	var sim []int
	if st != nil {
		sim = similarActiveIDs(ctx, st, id)
	}
	if len(sim) > 0 {
		ids := ""
		for i, s := range sim {
			if i > 0 {
				ids += ","
			}
			ids += strconv.Itoa(s)
		}
		fmt.Fprintln(stdout, `{"status":"approved","id":`+strconv.Itoa(id)+
			`,"similar_active":[`+ids+`],"hint":"merge candidate — flint approve --id `+
			strconv.Itoa(id)+` --supersede OLD or flint maintain --supersede OLD --by NEW"}`)
		return 0
	}
	fmt.Fprintln(stdout, `{"status":"approved","id":`+strconv.Itoa(id)+`}`)
	return 0
}

func init() { wire.Register("approve", RunApprove) }

type approveRowState struct {
	status string
	claim  string
}

func approveRowIsStub(ctx context.Context, st wire.Store, id int) bool {
	if st == nil {
		return false
	}
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT payload->>'stub' FROM knowledge WHERE id = $1`, []any{id})
	if err != nil || len(rows) == 0 || len(rows[0]) == 0 || rows[0][0] == nil {
		return false
	}
	return claimString(rows[0][0]) == "true"
}

func approveRowStatus(ctx context.Context, st wire.Store, id int) (approveRowState, bool) {
	if st == nil {
		return approveRowState{}, false
	}
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT status, COALESCE(claim, '') FROM knowledge WHERE id = $1`, []any{id})
	if err != nil || len(rows) == 0 || len(rows[0]) < 2 || rows[0][0] == nil {
		return approveRowState{}, false
	}
	return approveRowState{status: fmt.Sprint(rows[0][0]), claim: claimString(rows[0][1])}, true
}

func approveRowDomain(ctx context.Context, st wire.Store, id int) string {
	if st == nil {
		return ""
	}
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT COALESCE(domain, '') FROM knowledge WHERE id = $1`, []any{id})
	if err != nil || len(rows) == 0 || len(rows[0]) == 0 || rows[0][0] == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(claimString(rows[0][0])))
}

func sanitizeBasis(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func commitApproveBasis(ctx context.Context, st wire.Store, id int, from, to, basis string) {
	if st == nil || basis == "" || to == "" {
		return
	}
	if from == "" {
		from = "none"
	}
	if _, err := st.Commit(ctx, fmt.Sprintf(
		"approve: id=%d claim %s→%s basis=%s", id, from, to, basis)); err != nil {
		fmt.Fprintf(os.Stderr, "[flint] approve basis commit: %v\n", err)
	}
}

func resolveBulkClaim(ctx context.Context, st wire.Store, id int, claimFlag string) string {
	if claimFlag == "" {
		return ""
	}
	if rc, ok := knowledgeRowClaim(ctx, st, id); ok {
		if c := normalizeClaim(rc); c != "" && c != "event" && validClaims[c] {
			return ""
		}
	}
	return claimFlag
}

func joinIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, n := range ids {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

func runApproveBulk(ctx context.Context, st wire.Store, ids []int, claimFlag string, stdout io.Writer) int {
	var promoted, reclassified, noop, failedIDs, skippedPref []int
	for _, id := range ids {
		if approveRowDomain(ctx, st, id) == "preference" {
			skippedPref = append(skippedPref, id)
			continue
		}
		pre, preFound := approveRowStatus(ctx, st, id)
		claim := claimFlag
		if !(preFound && pre.status == store.StatusActive) {
			claim = resolveBulkClaim(ctx, st, id, claimFlag)
		}
		if _, err := ApproveWithClaim(ctx, st, id, claim); err != nil {
			if errors.Is(err, db.ErrNotFound) {
				BumpCurationCounter(ctx, st, "approve_not_found", 1)
			}
			failedIDs = append(failedIDs, id)
			continue
		}
		if preFound && pre.status == store.StatusActive {
			if c := normalizeClaim(claimFlag); c != "" && c != normalizeClaim(pre.claim) {
				reclassified = append(reclassified, id)
			} else {
				noop = append(noop, id)
			}
			continue
		}
		BumpCurationCounter(ctx, st, "approve_done", 1)
		bumpApproveOriginCounter(ctx, st, id)
		promoted = append(promoted, id)
	}
	extra := ""
	if len(reclassified) > 0 {
		extra += `,"reclassified":[` + joinIDs(reclassified) + `],"claim":` +
			quoteJSON(normalizeClaim(claimFlag))
	}
	if len(noop) > 0 {
		extra += `,"noop":[` + joinIDs(noop) + `]`
	}
	skippedExtra := ""
	if len(skippedPref) > 0 {
		skippedExtra = `,"skipped_preference":[` + joinIDs(skippedPref) + `]`
	}
	if len(failedIDs) == 0 {
		switch {
		case len(promoted) > 0:
			fmt.Fprintln(stdout, `{"status":"approved","ids":[`+joinIDs(promoted)+`]`+skippedExtra+extra+`}`)
		case len(reclassified) > 0:
			fmt.Fprintln(stdout, `{"status":"reclassified","ids":[`+joinIDs(reclassified)+
				`],"claim":`+quoteJSON(normalizeClaim(claimFlag))+extraNoop(noop)+skippedExtra+`}`)
		case len(noop) > 0:
			fmt.Fprintln(stdout, `{"status":"noop","ids":[`+joinIDs(noop)+`]`+skippedExtra+`}`)
		default:
			fmt.Fprintln(stdout, `{"status":"skipped_preference","skipped_preference":[`+joinIDs(skippedPref)+`]}`)
		}
		return 0
	}
	if len(promoted) == 0 && len(reclassified) == 0 && len(noop) == 0 {
		fmt.Fprintln(stdout, `{"status":"failed","failed":[`+joinIDs(failedIDs)+`]`+skippedExtra+`}`)
		return 1
	}
	fmt.Fprintln(stdout, `{"status":"partial","ids":[`+joinIDs(promoted)+`]`+extra+skippedExtra+
		`,"failed":[`+joinIDs(failedIDs)+`]}`)
	return 1
}

func extraNoop(noop []int) string {
	if len(noop) == 0 {
		return ""
	}
	return `,"noop":[` + joinIDs(noop) + `]`
}

func ApproveAllClaimed(ctx context.Context, st wire.Store) (approved, skipped []int, err error) {
	rows, err := wire.QueryOnce(ctx, st, `
		SELECT id, COALESCE(claim, '') FROM knowledge
		WHERE status = 'pending' AND invalid_at IS NULL
		ORDER BY valid_at, id`, nil)
	if err != nil {
		return nil, nil, err
	}
	approved = make([]int, 0)
	skipped = make([]int, 0)
	for _, r := range rows {
		if len(r) < 2 {
			continue
		}
		id, ok := render.CellToInt(r[0])
		if !ok || id < 1 {
			continue
		}
		c := normalizeClaim(claimString(r[1]))
		if c == "" || c == "event" || !validClaims[c] {
			skipped = append(skipped, id)
			continue
		}
		if _, aerr := ApproveWithClaim(ctx, st, id, ""); aerr != nil {
			skipped = append(skipped, id)
			continue
		}
		BumpCurationCounter(ctx, st, "approve_done", 1)
		bumpApproveOriginCounter(ctx, st, id)
		approved = append(approved, id)
	}
	return approved, skipped, nil
}

func approveOriginCounterKind(origin string) (string, bool) {
	switch origin {
	case "correction":
		return "correction_approved", true
	case "gap":
		return "gap_approved", true
	}
	return "", false
}

func bumpApproveOriginCounter(ctx context.Context, st wire.Store, id int) {
	if st == nil {
		return
	}
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT origin FROM knowledge WHERE id = $1`, []any{id})
	if err != nil || len(rows) == 0 || rows[0][0] == nil {
		return
	}
	kind, ok := approveOriginCounterKind(fmt.Sprint(rows[0][0]))
	if !ok {
		return
	}
	BumpCurationCounter(ctx, st, kind, 1)
}

type supersedeStore interface {
	Supersede(ctx context.Context, oldID, newID int, at time.Time) (int64, error)
}

func supersedeAfterApprove(ctx context.Context, st wire.Store, oldID, newID int) error {
	ss, ok := st.(supersedeStore)
	if !ok {
		return fmt.Errorf("supersede: injected store does not implement Supersede")
	}
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT status FROM knowledge WHERE id = $1`, []any{oldID})
	if err != nil {
		return err
	}
	if len(rows) == 0 || rows[0][0] == nil || fmt.Sprint(rows[0][0]) != store.StatusActive {
		return fmt.Errorf("supersede: id=%d is not active", oldID)
	}

	vrows, verr := wire.QueryOnce(ctx, st,
		`SELECT valid_at FROM knowledge WHERE id = $1`, []any{newID})
	if verr != nil {
		return verr
	}
	if len(vrows) == 0 || vrows[0][0] == nil {
		return fmt.Errorf("supersede: NEW missing id=%d", newID)
	}
	at, atOK := cellToTime(vrows[0][0])
	if !atOK {
		return fmt.Errorf("supersede: id=%d valid_at unreadable", newID)
	}
	if _, err := ss.Supersede(ctx, oldID, newID, at); err != nil {
		return err
	}
	_, err = st.Commit(ctx, fmt.Sprintf(
		"approve+supersede: id=%d superseded=%d (promotion merge path) [session:0]", newID, oldID))
	return err
}

func similarActiveIDs(ctx context.Context, st wire.Store, id int) []int {
	rows, err := wire.QueryOnce(ctx, st,
		`SELECT topic FROM knowledge WHERE id = $1`, []any{id})
	if err != nil || len(rows) == 0 || rows[0][0] == nil {
		return nil
	}
	key := topicSimilarityKey(fmt.Sprint(rows[0][0]))
	actives, err := wire.QueryOnce(ctx, st,
		`SELECT id, topic FROM knowledge WHERE status = 'active' AND invalid_at IS NULL AND id != $1`,
		[]any{id})
	if err != nil {
		return nil
	}
	return matchTopicPrefix(key, actives)
}
