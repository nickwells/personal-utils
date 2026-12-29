package main

import (
	"testing"
	"time"
)

func TestStability(t *testing.T) {
	prog := NewProg()
	prog.stable = 0.125
	prog.showRoughly = true
	p1 := newPlayer("P1", []uint{0, 1, 2})
	p2 := newPlayer("P2", []uint{1, 1, 1})
	prev := make([]observation, len(p1.r))

	// Choice 1 is the skipped diagonal. The other pairs must both have
	// completed new games and stayed strictly below the threshold.
	for _, tc := range []struct {
		name                string
		games, wins0, wins2 int
		want                bool
	}{
		{"no games", 0, 0, 0, false},
		{"first sample", 8, 4, 4, false},
		{"at threshold", 16, 8, 10, false},
		{"small changes", 32, 17, 19, true},
		{"no new games", 32, 17, 19, false},
		{"large change", 64, 48, 38, false},
	} {
		p1.r[0].totalWins, p1.r[0].myWins = tc.games, tc.wins0
		p1.r[2].totalWins, p1.r[2].myWins = tc.games, tc.wins2
		if got := prog.checkStability(p1, p2, prev); got != tc.want {
			t.Errorf("%s: got %t, want %t", tc.name, got, tc.want)
		}
	}
}

func TestTrialLimits(t *testing.T) {
	prog := NewProg()
	p1 := newPlayer("P1", []uint{0})
	p2 := newPlayer("P2", []uint{1})

	if n, done := prog.simulate(p1, p2); !done || n != prog.trials {
		t.Fatalf("fixed run: %d tosses, complete %t", n, done)
	}

	prog.stable = 0.01
	prog.deadline = time.Now().Add(-time.Second)
	if n, done := prog.simulate(p1, p2); done || n != 0 {
		t.Fatalf("expired run: %d tosses, complete %t", n, done)
	}

	// With one coin, either outcome completes a game. Every toss adds
	// one win, so the two checkpoints after the first are guaranteed.
	prog.coinCount = 1
	prog.stable = 0.75
	prog.deadline = time.Now().Add(time.Second)
	p1 = newPlayer("P1", []uint{0})
	p2 = newPlayer("P2", []uint{1})
	n, done := prog.simulate(p1, p2)
	if !done || n != 3*prog.trials || p1.r[0].totalWins != n {
		t.Errorf("stable run: %d tosses, %d games, complete %t",
			n, p1.r[0].totalWins, done)
	}
}
