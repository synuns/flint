package ops

import (
	"net/http/httptest"
	"testing"
)

func TestServeWindowDays(t *testing.T) {
	cases := []struct {
		raw  string
		base int
		want int
	}{
		{"", 14, 14},
		{"3", 14, 3},
		{"7", 30, 7},
		{"14", 7, 14},
		{"99", 14, 14},
		{"abc", 14, 14},
		{"0", 14, 14},
		{"-2", 14, 14},
		{"", 7, 7},
	}
	for _, c := range cases {
		target := "/"
		if c.raw != "" {
			target = "/?days=" + c.raw
		}
		r := httptest.NewRequest("GET", target, nil)
		if got := serveWindowDays(r, c.base); got != c.want {
			t.Errorf("serveWindowDays(days=%q, base=%d) = %d, want %d", c.raw, c.base, got, c.want)
		}
	}
}
