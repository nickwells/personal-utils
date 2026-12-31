package main

import (
	"fmt"
	"time"

	"github.com/nickwells/check.mod/v2/check"
	"github.com/nickwells/param.mod/v7/param"
	"github.com/nickwells/param.mod/v7/psetter"
)

// addParams adds the parameters for this program
func addParams(prog *Prog) param.PSetOptFunc {
	return func(ps *param.PSet) error {
		const (
			minTrials = 200
			minCoins  = 3
		)

		ps.Add("trials",
			psetter.Int[int]{
				Value: &prog.trials,
				Checks: []check.ValCk[int]{
					check.ValGE(minTrials),
				},
			},
			"how many coin tosses to perform, or the interval between"+
				" checks with -stable")

		ps.Add("stable",
			psetter.Float[float64]{
				Value: &prog.stable,
				Checks: []check.ValCk[float64]{
					check.ValGT(0.0), check.ValLT(1.0),
				},
			},
			"continue until all observed win probabilities change by"+
				" less than this fraction for two consecutive intervals"+
				" (e.g. 0.01 for one percentage point)")

		ps.Add("time-limit",
			psetter.Duration{
				Value: &prog.timeLimit,
				Checks: []check.ValCk[time.Duration]{
					check.ValGT[time.Duration](0),
				},
			},
			"maximum simulation time with -stable, shared by all"+
				" rows of -try-all")

		ps.Add("coins",
			psetter.Int[int]{
				Value: &prog.coinCount,
				Checks: []check.ValCk[int]{
					check.ValGE(minCoins),
				},
			},
			"how many coins should be chosen")

		copyCountParam := ps.Add("copy-count",
			psetter.Int[int]{
				Value: &prog.copyCount,
				Checks: []check.ValCk[int]{
					check.ValGE(0),
				},
			},
			"how many coins should be copied when generating player"+
				" number two's coin sequence")

		ps.Add("try-all",
			psetter.Bool{
				Value: &prog.tryAll,
			},
			"player 2 tries all the possible alternatives")

		ps.Add("show-win-count",
			psetter.Bool{
				Value: &prog.showWinCount,
			},
			"show the number of wins")

		ps.Add("show-run-info",
			psetter.Bool{
				Value: &prog.showRunInfo,
			},
			"show the run information where a run is a"+
				" sequence of wins by the same player")

		ps.Add("show-excess",
			psetter.Bool{
				Value: &prog.showExcess,
			},
			"show the difference between"+
				" the average win percentages between the two players")

		ps.Add("show-rough-results",
			psetter.Bool{
				Value: &prog.showRoughly,
			},
			"show the proportion of wins as the nearest 'neat' figure"+
				" within 1% of the actual figure (that's within 1/100 of"+
				" the percentage value)",
			param.AltNames("show-roughly"))

		ps.AddFinalCheck(func() error {
			if prog.copyCount >= prog.coinCount {
				return fmt.Errorf("the copy count (%d) must be less than"+
					" the number of coins (%d)",
					prog.copyCount, prog.coinCount)
			}

			return nil
		})

		ps.AddFinalCheck(func() error {
			if !copyCountParam.HasBeenSet() {
				prog.copyCount = prog.coinCount - 1
			}

			return nil
		})

		return nil
	}
}
