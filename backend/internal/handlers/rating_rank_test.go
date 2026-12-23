package handlers

import "testing"

func TestRatingRankPoolShares(t *testing.T) {
	// 平均点がすべて違う20件：AA 3件 / A 7件 / B 7件 / C 3件
	averages := make([]float64, 20)
	for i := range averages {
		averages[i] = 5 - float64(i)*0.1
	}
	pool := newRatingRankPool(averages)
	counts := map[string]int{}
	for _, a := range averages {
		counts[pool.rankFor(a)]++
	}
	want := map[string]int{"AA": 3, "A": 7, "B": 7, "C": 3}
	for rank, n := range want {
		if counts[rank] != n {
			t.Errorf("%s: got %d, want %d (all: %v)", rank, counts[rank], n, counts)
		}
	}
}

func TestRatingRankPoolShiftsWithScores(t *testing.T) {
	// 全体の点が下がっても、順位が同じならランクは同じ
	high := newRatingRankPool([]float64{5, 4.8, 4.6, 4.4, 4.2, 4.0, 3.8, 3.6, 3.4, 3.2})
	low := newRatingRankPool([]float64{3, 2.8, 2.6, 2.4, 2.2, 2.0, 1.8, 1.6, 1.4, 1.2})
	if high.rankFor(5) != "AA" || low.rankFor(3) != "AA" {
		t.Errorf("top should be AA: %s %s", high.rankFor(5), low.rankFor(3))
	}
	if high.rankFor(3.2) != "C" || low.rankFor(1.2) != "C" {
		t.Errorf("bottom should be C: %s %s", high.rankFor(3.2), low.rankFor(1.2))
	}
}

func TestRatingRankPoolTies(t *testing.T) {
	pool := newRatingRankPool([]float64{4, 4, 4, 4})
	for i := 0; i < 4; i++ {
		if got := pool.rankFor(4); got != "AA" {
			t.Errorf("tied scores should share the top rank, got %s", got)
		}
	}
}
