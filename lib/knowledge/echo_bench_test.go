package knowledge

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/synuns/flint/lib/db"
	"github.com/synuns/flint/lib/wire"
)

const echoBenchRowCount = 5000

var echoKoFiller = []string{
	"회의록", "스프린트", "마일스톤", "장애 대응", "릴리즈 노트",
	"코드 리뷰", "모니터링", "문서 정리", "가이드 초안", "체크리스트",
}

var echoEnFiller = []string{
	"release", "pipeline", "runbook", "checklist", "incident",
	"rollback", "deploy", "review", "dashboard", "canary",
}

func echoBenchRowText(i int) (string, string) {
	return fmt.Sprintf("%s %s 기록 %d", echoKoFiller[i%10], echoEnFiller[i%10], i%100),
		fmt.Sprintf("%s와 %s 항목을 %d번째 스프린트에서 점검했다. 다음 회의까지 초안을 정리하고 담당자 배정을 마친다.",
			echoKoFiller[(i+3)%10], echoEnFiller[(i+5)%10], i%90+1)
}

func echoBenchRows(n int) [][]any {
	rows := make([][]any, n)
	for i := 0; i < n; i++ {
		topic, summary := echoBenchRowText(i)
		switch {
		case i%1250 == 0:
			topic, summary = echoTestTopic, echoDupSummary
		case i%1250 == 1:
			topic, summary = echoTestTopic, echoContraSummary
		}
		rows[i] = []any{int64(i + 1), topic, summary}
	}
	return rows
}

type echoBenchStore struct {
	wire.HistoryStubs
	rows [][]any
}

func (s *echoBenchStore) Migrate(ctx context.Context) error { return nil }
func (s *echoBenchStore) InsertBatch(ctx context.Context, recs []map[string]any) ([]int, error) {
	return nil, nil
}
func (s *echoBenchStore) ExistsHash(ctx context.Context, h string) (bool, error) {
	return false, nil
}
func (s *echoBenchStore) ExistsProject(ctx context.Context, n string) (bool, error) {
	return false, nil
}
func (s *echoBenchStore) Commit(ctx context.Context, m string) (string, error) {
	return "", nil
}
func (s *echoBenchStore) Ping(ctx context.Context) error { return nil }
func (s *echoBenchStore) Close()                         {}
func (s *echoBenchStore) Query(ctx context.Context, sql string, args ...any) ([][]any, error) {
	if strings.Contains(sql, " FROM knowledge ") {
		return s.rows, nil
	}
	return nil, nil
}

func resetEchoScanGlobals(t testing.TB) {
	prevCap, prevDup := echoScanCap, echoDupThreshold
	echoScanCap, echoDupThreshold = 0, 0
	t.Cleanup(func() { echoScanCap, echoDupThreshold = prevCap, prevDup })
}

func TestEchoBenchCoversProductionPath(t *testing.T) {
	resetEchoScanGlobals(t)
	st := &fakeStore{rows: echoBenchRows(echoBenchRowCount)}
	got, err := EchoScan(context.Background(), st, echoTestTopic, echoDupSummary)
	if err != nil {
		t.Fatalf("EchoScan 에러: %v", err)
	}
	joined := strings.Join(st.queries, ";")
	if !strings.Contains(joined, "FROM knowledge WHERE invalid_at IS NULL LIMIT 5000") {
		t.Errorf("스캔 SQL에 프로덕션 경로 부재: %q", joined)
	}
	rel := map[string]bool{}
	for _, c := range got {
		rel[c.Relation] = true
	}
	if !rel[EchoRelationDuplicates] || !rel[EchoRelationContradicts] {
		t.Errorf("후보 관계 = %v, want duplicates+contradicts(스코어링 경로 활성)", rel)
	}
}

func echoBenchConn(b *testing.B) wire.Store {
	if dsn, real := seamRealDSN(); real {
		pool, err := db.Connect(context.Background(), dsn)
		if err != nil {
			b.Fatalf("SUPERLITE_REAL 지정인데 real DB 연결 실패 — fake 수치가 real로 오인됨: %v", err)
		}
		b.Cleanup(pool.Close)
		return &echoPoolStore{pool: pool}
	}
	return &echoBenchStore{rows: echoBenchRows(echoBenchRowCount)}
}

func BenchmarkEchoScan(b *testing.B) {
	resetEchoScanGlobals(b)
	st := echoBenchConn(b)
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := EchoScan(ctx, st, echoTestTopic, echoDupSummary); err != nil {
			b.Fatal(err)
		}
	}
}
