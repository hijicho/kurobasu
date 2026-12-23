package handlers

import (
	"math"
	"sort"

	"github.com/hageruto/kurobasu/internal/repository"
)

// 評価ランク（AA / A / B / C）は、平均点の固定の線ではなく、同じ年度・学期で
// 評価が1件以上ある授業の中での順位（相対評価）で決める。
// 上位から AA 15% / A 35% / B 35% / C 15%。授業の評価が変わっても、
// リクエストのたびに今の平均点で並べ直すので、この割合は保たれる。
//
// 同じ平均点の授業は同じランクにする（上の順位にそろえる）。そのため同点が
// 多いと、割合は少しずれることがある。授業が少ないとき（3件以下）は AA と C が出ない。
const (
	ratingShareAA = 0.15 // AA と C の割合（上と下で同じ数にする）
	ratingShareA  = 0.35
)

const ratingAverageEpsilon = 1e-9

// ratingRankPool は、比べる授業全体の平均点を高い順に並べたもの。
type ratingRankPool struct {
	sorted []float64
}

func newRatingRankPool(averages []float64) *ratingRankPool {
	s := append([]float64(nil), averages...)
	sort.Sort(sort.Reverse(sort.Float64Slice(s)))
	return &ratingRankPool{sorted: s}
}

// loadRatingRankPool は、その年度・学期の評価がある授業の平均点を読み込む。
// 読み込めなかったときは nil を返す（ランクは付けない）。
func loadRatingRankPool(academicYear int16, term string) *ratingRankPool {
	repo := &repository.OfferingRatingRepository{}
	averages, err := repo.GetRatedAveragesByTerm(academicYear, term)
	if err != nil {
		return nil
	}
	return newRatingRankPool(averages)
}

// rankFor は、平均点 average の授業のランクを返す。
func (p *ratingRankPool) rankFor(average float64) string {
	n := len(p.sorted)
	// 自分より平均点が高い授業の数 = 自分の順位（0始まり、同点は上にそろえる）
	above := sort.Search(n, func(i int) bool { return p.sorted[i] <= average+ratingAverageEpsilon })
	if n == 0 {
		n = 1
	}
	edge := int(math.Round(float64(n) * ratingShareAA)) // AA と C の件数
	switch {
	case above < edge:
		return "AA"
	case above < int(math.Round(float64(n)*(ratingShareAA+ratingShareA))):
		return "A"
	case above < n-edge:
		return "B"
	default:
		return "C"
	}
}

// rankPtr は、評価があればランクを、なければ nil を返す。
func (p *ratingRankPool) rankPtr(summary repository.OfferingRatingSummary) *string {
	if p == nil || summary.SampleCount == 0 {
		return nil
	}
	rank := p.rankFor(summary.AverageScore)
	return &rank
}
