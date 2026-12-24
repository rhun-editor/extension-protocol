package main

import (
	"strings"
	"testing"
)

func TestHomeWritePath(t *testing.T) {
	for _, c := range []struct {
		path string
		ok   bool
	}{
		{".claude", true},
		{".config/claude", true},
		{"a..b", true},
		{"..", false},
		{"../x", false},
		{"a/../b", false},
		{"a/..", false},
		{"/etc", false},
		{"~/x", false},
		{strings.Repeat("a", 256), true},
		{strings.Repeat("a", 257), false},
	} {
		if got := homeWritePath(c.path); got != c.ok {
			t.Errorf("homeWritePath(%q) = %v, want %v", c.path, got, c.ok)
		}
	}
}

func TestWhereLocalHomeWrite(t *testing.T) {
	m := &manifest{where: "local", needs: map[string]string{"home.write": ".claude"}}
	if whereProblem(m) == "" {
		t.Error("where = local with home.write: no problem reported")
	}
	m.where = "workspace"
	if p := whereProblem(m); p != "" {
		t.Errorf("where = workspace with home.write: %s", p)
	}
}
