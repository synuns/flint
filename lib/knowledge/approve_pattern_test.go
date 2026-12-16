package knowledge

import (
	"strings"
	"testing"
)

type stubRowFake struct {
	stubVal any
}

func (o *stubRowFake) fn(sql string, args []any) ([][]any, error) {
	if strings.Contains(sql, "payload->>'stub'") {
		if o.stubVal == nil {
			return nil, nil
		}
		return [][]any{{o.stubVal}}, nil
	}
	return nil, nil
}

func TestApproveRejectsStub(t *testing.T) {
	t.Run("stub 후보 승격 거부", func(t *testing.T) {
		rows := &stubRowFake{stubVal: "true"}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--id", "9"})
		if code != 3 {
			t.Fatalf("exit = %d, want 3 (out: %s)", code, out)
		}
		want := `{"error":"stub_procedure","id":9}`
		if got := strings.TrimSpace(out); got != want {
			t.Errorf("out = %q, want %q", got, want)
		}
		if len(f.approveIDs) != 0 {
			t.Errorf("stub 행 Approve 호출되면 안 됨: %v", f.approveIDs)
		}
	})
	t.Run("일반 pending 행 승격 불변", func(t *testing.T) {
		rows := &stubRowFake{}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--id", "9"})
		if code != 0 {
			t.Fatalf("exit = %d, want 0 (out: %s)", code, out)
		}
		if !strings.Contains(out, `"status":"approved"`) {
			t.Errorf("out = %q, want approved JSON", out)
		}
		if len(f.approveIDs) != 1 || f.approveIDs[0] != 9 {
			t.Errorf("Approve ids=%v, want [9]", f.approveIDs)
		}
	})
	t.Run("stub=false 행 통과", func(t *testing.T) {
		rows := &stubRowFake{stubVal: "false"}
		f := &approveStoreFake{fakeStore: &fakeStore{queryFn: rows.fn}}
		out, code := runApproveStore(t, f, []string{"--id", "9"})
		if code != 0 {
			t.Fatalf("exit = %d, want 0 (out: %s)", code, out)
		}
		if !strings.Contains(out, `"status":"approved"`) {
			t.Errorf("out = %q, want approved JSON", out)
		}
	})
}
