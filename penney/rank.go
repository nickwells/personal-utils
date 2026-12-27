package main

import (
	"cmp"
	"io"
	"slices"

	"github.com/nickwells/col.mod/v6/col"
	"github.com/nickwells/col.mod/v6/colfmt"
	"github.com/nickwells/mathutil.mod/v2/mathutil"
)

// rankedChoices returns choice indices in descending order of win rate.
// Keep the original choice order for ties and put unplayed pairs last.
func (p player) rankedChoices() []int {
	order := make([]int, len(p.r))
	for i := range order {
		order[i] = i
	}

	slices.SortStableFunc(order, func(i, j int) int {
		a, b := p.r[i], p.r[j]
		if a.totalWins == 0 || b.totalWins == 0 {
			return cmp.Compare(b.totalWins, a.totalWins)
		}

		return cmp.Compare(float64(b.myWins)/float64(b.totalWins),
			float64(a.myWins)/float64(a.totalWins))
	})

	return order
}

// reportRankings simulates each first choice against all distinct replies.
func (prog Prog) reportRankings(w io.Writer, choices []uint) error {
	rpt := col.NewReportOrPanic(col.NewHeaderOrPanic(), w,
		col.New(&colfmt.String{W: prog.coinCount}, "P1"),
		col.New(&colfmt.String{W: prog.coinCount}, "P2"),
		col.New(&colfmt.Int{W: mathutil.Digits(len(choices) - 1)}, "rank"),
		col.New(&colfmt.Percent{W: choiceWidth, Prec: choicePrec}, "P2 wins"))

	for i, first := range choices {
		replies := slices.Concat(choices[:i], choices[i+1:])
		firsts := make([]uint, len(replies))
		for j := range firsts {
			firsts[j] = first
		}

		p2 := newPlayer("P2", replies)
		prog.play(newPlayer("P1", firsts), p2)

		for rank, idx := range p2.rankedChoices() {
			var position, rate any = col.Skip{}, col.Skip{}
			if p2.r[idx].totalWins > 0 {
				position = rank + 1
				rate = p2.r[idx].percVal(prog)
			}

			err := rpt.PrintRow(prog.uintToStr(first), prog.uintToStr(replies[idx]), position, rate)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
