package main

import (
	"slices"
	"strings"
	"testing"
)

func TestRankedChoices(t *testing.T) {
	p := player{r: []results{
		{myWins: 4, totalWins: 8},
		{},
		{myWins: 3, totalWins: 4},
		{myWins: 1, totalWins: 2},
		{myWins: 0, totalWins: 3},
	}}

	// Rank by proportion, keep tied entries in order and distinguish
	// a measured zero from a pair that has not finished a game.
	want := []int{2, 0, 3, 4, 1}
	if got := p.rankedChoices(); !slices.Equal(got, want) {
		t.Errorf("ranked choices = %v, want %v", got, want)
	}
}

func TestReportRankings(t *testing.T) {
	prog := NewProg()
	prog.trials = 0 // all replies are unranked and stay in choice order
	choices := prog.makeAllPossibleChoices()

	var out strings.Builder
	if err := prog.reportRankings(&out, choices); err != nil {
		t.Fatal(err)
	}

	rows := strings.Split(strings.TrimSpace(out.String()), "\n")
	const headerRows = 2
	if want := headerRows + len(choices)*(len(choices)-1); len(rows) != want {
		t.Fatalf("got %d rows, want %d", len(rows), want)
	}

	row := headerRows
	for _, first := range choices {
		for _, second := range choices {
			if first == second {
				continue
			}

			want := []string{prog.uintToStr(first), prog.uintToStr(second)}
			if got := strings.Fields(rows[row]); !slices.Equal(got, want) {
				t.Errorf("row %d = %v, want %v", row, got, want)
			}

			row++
		}
	}
}
