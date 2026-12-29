package main

import (
	"math"
	"math/rand/v2"
	"strings"
	"time"
)

// Prog holds program parameters and status
type Prog struct {
	trials             int
	stable             float64
	timeLimit          time.Duration
	deadline           time.Time
	coinCount          int
	copyCount          int // must be < coinCount
	leadingPickupShift int // must be < coinCount
	tryAll             bool
	showWinCount       bool
	showRunInfo        bool
	showRoughly        bool
	showExcess         bool
}

// NewProg returns a new Prog instance with the default values set
func NewProg() *Prog {
	const (
		dfltTrials    = 1000
		dfltTimeLimit = 10 * time.Second
		dfltCoinCount = 3
		dfltCopyCount = 2
	)

	return &Prog{
		trials:             dfltTrials,
		timeLimit:          dfltTimeLimit,
		coinCount:          dfltCoinCount,
		copyCount:          dfltCopyCount,
		leadingPickupShift: 1,
	}
}

// uintToStr converts a uint, less than the limit into a string of
// H's and T's
func (prog Prog) uintToStr(v uint) string {
	coins := [2]string{"H", "T"}

	var str strings.Builder

	for i := prog.coinCount - 1; i >= 0; i-- {
		cIdx := (v & (1 << i)) >> i
		str.WriteString(coins[cIdx])
	}

	return str.String()
}

// choiceCount returns the number of choices corresponding to the coinCount
func (prog Prog) choiceCount() int {
	return 1 << prog.coinCount
}

// makeAllPossibleChoices creates the full set of choices of values
func (prog Prog) makeAllPossibleChoices() []uint {
	limit := prog.choiceCount()
	choices := make([]uint, 0, limit)

	for i := range limit {
		choices = append(choices, uint(i)) //nolint:gosec
	}

	return choices
}

// makeOtherChoices constructs the other (winning) choices given the choices
// of the first player
func (prog Prog) makeOtherChoices(choices []uint) []uint {
	otherChoices := make([]uint, 0, len(choices))
	shift := prog.coinCount - prog.copyCount
	shiftMask := makeShiftMask(prog.coinCount, shift, prog.leadingPickupShift)

	for _, c := range choices {
		oc := c >> shift
		leadingBits := ((^c) & shiftMask) << uint(prog.leadingPickupShift) //nolint:gosec
		oc |= leadingBits
		otherChoices = append(otherChoices, oc)
	}

	return otherChoices
}

// makeBitMask returns a bit-mask of length bitCount
func makeBitMask(bitCount int) uint {
	var bm uint
	for range bitCount {
		bm = (bm << 1) | 1
	}

	return bm
}

// makeShiftMask returns a bit-mask covering just the unshifted bits in the
// value
func makeShiftMask(maxLen, shift, leadingPickupShift int) uint {
	var bm uint

	for i := range maxLen {
		var nextBit uint = 1

		if i >= shift {
			nextBit = 0
		}

		bm = (bm << 1) | nextBit
	}

	return bm >> uint(leadingPickupShift) //nolint:gosec
}

// simulate returns the number of tosses and whether the run finished in time.
func (prog Prog) simulate(p1, p2 *player) (int, bool) {
	flips := make([]int, len(p1.choices))

	var match uint

	mask := makeBitMask(prog.coinCount)

	var previous []observation
	if prog.stable > 0 {
		previous = make([]observation, len(p1.r))
	}

	lastStable := false
	nextCheck := prog.trials

	for n := 0; ; n++ {
		if prog.stable > 0 && !time.Now().Before(prog.deadline) {
			return n, false
		}

		if n == nextCheck {
			if prog.stable == 0 {
				return n, true
			}

			stable := prog.checkStability(p1, p2, previous)
			if stable && lastStable {
				return n, true
			}

			lastStable = stable
			nextCheck += prog.trials
		}

		toss := uint(rand.IntN(2)) //nolint:gosec,mnd
		match <<= 1
		match |= toss
		match &= mask

		for c, fc := range flips {
			fc++

			if fc >= int(prog.coinCount) {
				switch match {
				case p1.choices[c]:
					p1.r[c].notify(fc, p1.ID)
					p2.r[c].notify(fc, p1.ID)
					fc = 0
				case p2.choices[c]:
					p1.r[c].notify(fc, p2.ID)
					p2.r[c].notify(fc, p2.ID)
					fc = 0
				}
			}

			flips[c] = fc
		}
	}
}

type observation struct {
	games int
	rate  float64
}

// checkStability compares cumulative rates without display rounding. A pair
// with no new completed games provides no evidence of stability.
func (prog Prog) checkStability(p1, p2 *player, previous []observation) bool {
	stable := true

	for i, r := range p1.r {
		if p1.choices[i] == p2.choices[i] { // blank diagonal of -try-all
			continue
		}

		old := previous[i]
		if r.totalWins == old.games {
			stable = false
			continue
		}

		// P2's rate is the complement of P1's, so their changes are equal.
		rate := float64(r.myWins) / float64(r.totalWins)
		if old.games == 0 || math.Abs(rate-old.rate) >= prog.stable {
			stable = false
		}

		previous[i] = observation{games: r.totalWins, rate: rate}
	}

	return stable
}
