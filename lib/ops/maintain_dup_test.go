package ops

import (
	"context"
	"errors"
	"testing"

	"github.com/synuns/flint/lib/db"
)

type t3ConflictFakeStore struct {
	groups []db.ConflictGroup
	err    error
}

func (f *t3ConflictFakeStore) ConflictGroups(ctx context.Context, limit int) ([]db.ConflictGroup, error) {
	return f.groups, f.err
}

func TestCountConflictPairs(t *testing.T) {
	cs := &t3ConflictFakeStore{groups: []db.ConflictGroup{
		{Topic: "t3-충돌", IDs: []int{1, 2}, Summaries: []string{"가나다라마바사", "아자차카타파하"}},
		{Topic: "t3-동일", IDs: []int{3, 4}, Summaries: []string{"동일한 합성 요약", "동일한 합성 요약"}},
	}}
	n, err := CountConflictPairs(context.Background(), cs, 10)
	if err != nil {
		t.Fatalf("CountConflictPairs err = %v", err)
	}
	if n != 1 {
		t.Errorf("CountConflictPairs = %d, want 1(그룹 2 중 충돌 1)", n)
	}
}

func TestCountConflictPairsError(t *testing.T) {
	wantErr := errors.New("synthetic query failure")
	n, err := CountConflictPairs(context.Background(), &t3ConflictFakeStore{err: wantErr}, 10)
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
	if n != 0 {
		t.Errorf("오류 시 계수 = %d, want 0", n)
	}
}
