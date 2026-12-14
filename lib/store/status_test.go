package store

import "testing"

func TestStatusVocabularySortedStable(t *testing.T) {
	want := []string{"pending", "active", "invalidated", "hold"}
	for i := 0; i < 2; i++ {
		got := StatusVocabulary()
		if len(got) != len(want) {
			t.Fatalf("호출 %d: 길이 %d, want %d", i, len(got), len(want))
		}
		for j := range want {
			if got[j] != want[j] {
				t.Fatalf("호출 %d 위치 %d = %q, want %q", i, j, got[j], want[j])
			}
		}
	}
}

func TestStatusConstants(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"StatusPending", StatusPending, "pending"},
		{"StatusActive", StatusActive, "active"},
		{"StatusInvalidated", StatusInvalidated, "invalidated"},
		{"StatusHold", StatusHold, "hold"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

func TestIsValidStatus(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"pending", true},
		{"active", true},
		{"invalidated", true},
		{"hold", true},
		{"superseded", false},
		{"", false},
		{"Pending", false},
		{"active ", false},
	}
	for _, c := range cases {
		if got := IsValidStatus(c.in); got != c.want {
			t.Errorf("IsValidStatus(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestPipelineBranchesUseConsts(t *testing.T) {
	if got := Classify("knowledge", 0.5, 0.8); got != StatusPending {
		t.Errorf("Classify 낮은 신뢰도 = %q, want StatusPending(%q)", got, StatusPending)
	}
	if got := Classify("knowledge", 0.9, 0.8); got != StatusActive {
		t.Errorf("Classify 높은 신뢰도 = %q, want StatusActive(%q)", got, StatusActive)
	}
	if got := Classify("session", 0.1, 0.8); got != StatusActive {
		t.Errorf("Classify session = %q, want StatusActive(%q)", got, StatusActive)
	}
}
