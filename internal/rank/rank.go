// Package rank combines catalog quality/speed with compat fit scores for ordering models.
package rank

import (
	"math"
	"sort"

	"modelpilot/internal/catalog"
)

// Default subjective scale for catalog quality_score / speed_score (see README).
const (
	DefaultQualityScore = 5.0
	DefaultSpeedScore   = 5.0
	// ScoreScaleMax normalizes catalog scores to [0,1] before applying weights.
	ScoreScaleMax = 10.0
)

// Weights controls the blend: Quality·norm + Speed·norm + Fit·fit.
// DefaultWeights sums to 1.0 (0.5 quality + 0.3 speed + 0.2 fit).
type Weights struct {
	Quality float64
	Speed   float64
	Fit     float64
}

// DefaultWeights matches the MVP plan: 0.5×quality + 0.3×speed + 0.2×fit (after normalization).
var DefaultWeights = Weights{Quality: 0.5, Speed: 0.3, Fit: 0.2}

// Candidate is one model with a fit score from compat (already in [0,1]).
type Candidate struct {
	Model catalog.Model
	Fit   float64
}

// Ranked is a candidate with the computed rank score and normalized components.
type Ranked struct {
	Model     catalog.Model
	Fit       float64
	Score     float64
	Quality01 float64 // normalized quality in [0,1]
	Speed01   float64 // normalized speed in [0,1]
}

// Score computes the weighted sum: wQ·qualityNorm + wS·speedNorm + wF·fit.
// Missing QualityScore / SpeedScore use DefaultQualityScore / DefaultSpeedScore.
// Catalog scores are divided by ScoreScaleMax and clamped to [0,1].
func Score(m catalog.Model, fit float64, w Weights) float64 {
	qn := qualityNorm(m)
	sn := speedNorm(m)
	f := clamp01(fit)
	return w.Quality*qn + w.Speed*sn + w.Fit*f
}

// Rank sorts candidates by Score descending (highest first) using weights w.
func Rank(candidates []Candidate, w Weights) []Ranked {
	if len(candidates) == 0 {
		return nil
	}
	out := make([]Ranked, 0, len(candidates))
	for _, c := range candidates {
		qn := qualityNorm(c.Model)
		sn := speedNorm(c.Model)
		f := clamp01(c.Fit)
		sc := w.Quality*qn + w.Speed*sn + w.Fit*f
		out = append(out, Ranked{
			Model:     c.Model,
			Fit:       c.Fit,
			Score:     sc,
			Quality01: qn,
			Speed01:   sn,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Model.ID < out[j].Model.ID
		}
		return out[i].Score > out[j].Score
	})
	return out
}

func qualityNorm(m catalog.Model) float64 {
	q := DefaultQualityScore
	if m.QualityScore != nil {
		q = *m.QualityScore
	}
	return clamp01(q / ScoreScaleMax)
}

func speedNorm(m catalog.Model) float64 {
	s := DefaultSpeedScore
	if m.SpeedScore != nil {
		s = *m.SpeedScore
	}
	return clamp01(s / ScoreScaleMax)
}

func clamp01(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
