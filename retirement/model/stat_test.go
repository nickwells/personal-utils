package model

import (
	"testing"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestInsert(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		val       float64
		valSlc    []float64
		discard   discardType
		expResult []float64
	}{
		{
			ID:        testhelper.MkID("from start, one entry"),
			val:       11,
			valSlc:    []float64{10},
			discard:   DropFromStart,
			expResult: []float64{11},
		},
		{
			ID:        testhelper.MkID("from end, one entry"),
			val:       8,
			valSlc:    []float64{9},
			discard:   DropFromEnd,
			expResult: []float64{8},
		},
		{
			ID:        testhelper.MkID("from start, biggest"),
			val:       11,
			valSlc:    []float64{9, 10},
			discard:   DropFromStart,
			expResult: []float64{10, 11},
		},
		{
			ID:        testhelper.MkID("from end, smallest"),
			val:       8,
			valSlc:    []float64{9, 10},
			discard:   DropFromEnd,
			expResult: []float64{8, 9},
		},
		{
			ID:        testhelper.MkID("from start, dup biggest"),
			val:       11,
			valSlc:    []float64{9, 10, 11},
			discard:   DropFromStart,
			expResult: []float64{10, 11, 11},
		},
		{
			ID:        testhelper.MkID("from end, dup smallest"),
			val:       9,
			valSlc:    []float64{9, 10, 11},
			discard:   DropFromEnd,
			expResult: []float64{9, 9, 10},
		},
		{
			ID:        testhelper.MkID("from start, dup middle"),
			val:       10,
			valSlc:    []float64{9, 10, 11},
			discard:   DropFromStart,
			expResult: []float64{10, 10, 11},
		},
		{
			ID:        testhelper.MkID("from end, dup middle"),
			val:       10,
			valSlc:    []float64{9, 10, 11},
			discard:   DropFromEnd,
			expResult: []float64{9, 10, 10},
		},
	}

	for _, tc := range testCases {
		insert(tc.val, tc.valSlc, tc.discard)

		testhelper.DiffSliceFloat(t,
			tc.IDStr(), "insert val",
			tc.valSlc, tc.expResult, 0.0)
	}
}

func TestMerge(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		s1, s2, expResult []float64
	}{
		{
			ID:        testhelper.MkID("overlap"),
			s1:        []float64{1, 2, 3},
			s2:        []float64{2, 3, 4},
			expResult: []float64{1, 2, 2, 3, 3, 4},
		},
		{
			ID:        testhelper.MkID("s1 empty"),
			s1:        []float64{},
			s2:        []float64{2, 3, 4},
			expResult: []float64{2, 3, 4},
		},
		{
			ID:        testhelper.MkID("s2 empty"),
			s1:        []float64{1, 2, 3},
			s2:        []float64{},
			expResult: []float64{1, 2, 3},
		},
		{
			ID:        testhelper.MkID("both empty"),
			s1:        []float64{},
			s2:        []float64{},
			expResult: []float64{},
		},
		{
			ID:        testhelper.MkID("s1 nil"),
			s2:        []float64{2, 3, 4},
			expResult: []float64{2, 3, 4},
		},
		{
			ID:        testhelper.MkID("s2 nil"),
			s1:        []float64{1, 2, 3},
			expResult: []float64{1, 2, 3},
		},
		{
			ID:        testhelper.MkID("both nil"),
			expResult: []float64{},
		},
	}

	for _, tc := range testCases {
		result := merge(tc.s1, tc.s2)

		testhelper.DiffSliceFloat(t,
			tc.IDStr(), "merge val",
			result, tc.expResult, 0.0)
	}
}

func TestAddVal(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		size    int
		vals    []float64
		expStat Stat
	}{
		{
			ID:   testhelper.MkID("size 3, 4 vals"),
			size: 3,
			vals: []float64{10, 10, 10, 5},
			expStat: Stat{
				count: 4,
				sum:   35,
				sumSq: 325,
				mins:  []float64{5, 10, 10},
				maxs:  []float64{10, 10, 10},
			},
		},
		{
			ID:   testhelper.MkID("size 3, 2 vals"),
			size: 3,
			vals: []float64{10, 5},
			expStat: Stat{
				count: 2,
				sum:   15,
				sumSq: 125,
				mins:  []float64{5, 10},
				maxs:  []float64{5, 10},
			},
		},
	}

	for _, tc := range testCases {
		s := NewStatOrPanic(tc.size)
		for _, v := range tc.vals {
			s.addVal(v)
		}

		testhelper.DiffAnyVal(t,
			tc.IDStr(), "added val",
			*s, tc.expStat)
	}
}

func TestMergeVal(t *testing.T) {
	stat1 := *NewStatOrPanic(5)

	testCases := []struct {
		testhelper.ID
		s1      Stat
		s2      Stat
		expStat Stat
	}{
		{
			ID: testhelper.MkID("..."),
			s1: Stat{
				count: 2,
				sum:   15,
				sumSq: 125,
				mins:  []float64{5, 10},
				maxs:  []float64{5, 10},
			},
			s2: Stat{
				count: 2,
				sum:   15,
				sumSq: 125,
				mins:  []float64{5, 10},
				maxs:  []float64{5, 10},
			},
			expStat: Stat{
				count: 4,
				sum:   30,
				sumSq: 250,
				mins:  []float64{5, 5},
				maxs:  []float64{10, 10},
			},
		},

		{
			ID: testhelper.MkID("empty stat1 with excess capacity"),
			s1: stat1,
			s2: Stat{
				count: 2,
				sum:   15,
				sumSq: 125,
				mins:  []float64{5, 10},
				maxs:  []float64{5, 10},
			},
			expStat: Stat{
				count: 2,
				sum:   15,
				sumSq: 125,
				mins:  []float64{5, 10},
				maxs:  []float64{5, 10},
			},
		},
	}

	for _, tc := range testCases {
		tc.s1.mergeVal(&tc.s2)

		testhelper.DiffAnyVal(t,
			tc.IDStr(), "merged val",
			tc.s1, tc.expStat)
	}
}
