package ops

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

func statusMetaStore(t *testing.T, meta map[string]string, metaQueries *int, metaErr error) *fakeStore {
	t.Helper()
	return &fakeStore{queryFn: func(sql string, args []any) ([][]any, error) {
		if strings.Contains(sql, "FROM meta WHERE key = 'schema_version'") {
			return [][]any{{strconv.Itoa(db.LatestSchemaVersion)}}, nil
		}
		if strings.Contains(sql, "FROM knowledge_reads") && strings.Contains(sql, "count(*)") {
			return [][]any{{int64(2)}}, nil
		}
		if strings.Contains(sql, "FROM hot_events") {
			return [][]any{{"1,2"}}, nil
		}
		if strings.Contains(sql, "FROM meta") {
			if metaQueries != nil {
				*metaQueries++
			}
			if metaErr != nil {
				return nil, metaErr
			}
			if strings.Contains(sql, "SELECT key, value") {
				var rows [][]any
				for k, v := range meta {
					rows = append(rows, []any{k, v})
				}
				return rows, nil
			}
			if len(args) == 1 {
				if k, ok := args[0].(string); ok {
					if v, has := meta[k]; has {
						return [][]any{{v}}, nil
					}
				}
			}
			return nil, nil
		}
		return nil, nil
	}}
}

func TestStatusMetaRoundtripsPerKey(t *testing.T) {
	statusSeams(t, func(context.Context, wire.Store, string) (string, error) { return "", nil })
	metaQ := 0
	f := statusMetaStore(t, map[string]string{
		"last_write_at": "2026-11-27T10:00:00Z",
		"last_hot_at":   "2026-11-27T11:00:00Z",
		"last_read_at":  "2026-11-27T12:00:00Z",
	}, &metaQ, nil)
	var out strings.Builder
	if code := RunStatus(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunStatus exit = %d: %s", code, out.String())
	}
	if metaQ != 8 {
		t.Errorf("meta 읽기 왕복 %d회, want 8(schema_version·thresholds 일괄 각 1 + last_*·fallback·vault·scan_stats 키당 1왕복 파라미터화 조회)", metaQ)
	}
}

func TestStatusGoldenJSONBytes(t *testing.T) {
	statusSeams(t, func(context.Context, wire.Store, string) (string, error) { return "", nil })
	t.Setenv("FLINT_DSN", "postgresql://flint:flint-dev@localhost:5434/flint")
	withComposePs(t, func(context.Context) ([]byte, error) {
		return []byte(`[{"Name":"flint-doltgres-1","State":"running","Publishers":[{"PublishedPort":5434}]}]`), nil
	})
	withEngineStats(t, func(context.Context) ([]byte, error) {
		return []byte("{\"Name\":\"flint-doltgres-1\",\"MemUsage\":\"50.5MiB / 3.84GiB\"}\n"), nil
	})
	meta := map[string]string{
		"last_write_at":       "2026-11-27T10:00:00Z",
		"last_hot_at":         "2026-11-27T11:00:00Z",
		"last_read_at":        "2026-11-27T12:00:00Z",
		"read_fallback_calls": "9",
		"vault_last_scan":     `{"at":"2026-11-26T01:02:03Z","files":5,"changed":2}`,
	}
	f := statusMetaStore(t, meta, nil, nil)
	var out strings.Builder
	if code := RunStatus(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("RunStatus exit = %d: %s", code, out.String())
	}
	want := "{\"status\":\"ok\",\"schema_version\":\"" + strconv.Itoa(db.LatestSchemaVersion) + "\",\"pending\":0,\"hot_calls\":0,\"hot_p95\":0,\"read_calls\":0," +
		"\"read_zero_pct\":0,\"last_write_at\":\"2026-11-27T10:00:00Z\",\"last_hot_at\":\"2026-11-27T11:00:00Z\"," +
		"\"last_read_at\":\"2026-11-27T12:00:00Z\",\"read_fallback_calls\":9,\"read_calls_14d\":0,\"read_zero_pct_14d\":0," +
		"\"read_zero_near_pct_14d\":0,\"read_window_days\":14,\"hot_bytes_14d\":0,\"read_bytes_14d\":0,\"read_bytes_p95\":0," +
		"\"hot_bytes_p95\":0,\"vault_indexed_at\":\"2026-11-26T01:02:03Z\",\"vault_files\":5,\"vault_changed\":2," +
		"\"scan_echo_calls\":0,\"scan_echo_p95_us\":0,\"scan_suggest_calls\":0,\"scan_suggest_p95_us\":0," +
		"\"engine_mem_mb\":50}\n"
	if out.String() != want {
		t.Errorf("status JSON 골든 불일치:\ngot  %q\nwant %q", out.String(), want)
	}
}

func TestStatusMetaErrorKeepsDefaults(t *testing.T) {
	statusSeams(t, func(context.Context, wire.Store, string) (string, error) { return "", nil })
	f := statusMetaStore(t, nil, nil, errors.New("meta down"))
	var out strings.Builder
	if code := RunStatus(context.Background(), f, nil, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("meta 조회 실패 시 exit = %d, want 0(기본값 승계): %s", code, out.String())
	}
	for _, nullKey := range []string{`"last_write_at":null`, `"vault_indexed_at":null`} {
		if !strings.Contains(out.String(), nullKey) {
			t.Errorf("기본값 경로 %s 부재: %s", nullKey, out.String())
		}
	}
}
