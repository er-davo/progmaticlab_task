package main

import "testing"

func TestEval(t *testing.T) {
	cases := []struct {
		expr string
		want int64
	}{
		{"98+76-5+43-2-10", 200},
		{"9+8", 17},
		{"9-8", 1},
		{"9876543210", 9876543210},
		{"1+2-3", 0},
	}
	for _, c := range cases {
		if got := eval(c.expr); got != c.want {
			t.Errorf("eval(%q) = %d, want %d", c.expr, got, c.want)
		}
	}
}

func TestSolveFindsKnownSolution(t *testing.T) {
	solutions := solve("9876543210")
	if len(solutions) == 0 {
		t.Fatal("no solutions found")
	}
	const known = "98+76-5+43-2-10"
	found := false
	for _, s := range solutions {
		if eval(s) != target {
			t.Fatalf("solution %q evaluates to %d, want %d", s, eval(s), target)
		}
		if s == known {
			found = true
		}
	}
	if !found {
		t.Fatalf("known solution %q not found", known)
	}
}
