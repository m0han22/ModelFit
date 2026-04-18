package rank_test

import (
	"testing"

	"modelpilot/internal/catalog"
	"modelpilot/internal/rank"
)

func TestScore_missingScoresUseDefaults(t *testing.T) {
	m := catalog.Model{ID: "x"}
	want := 0.5*rank.DefaultWeights.Quality + 0.5*rank.DefaultWeights.Speed
	if got := rank.Score(m, 0, rank.DefaultWeights); got != want {
		t.Fatalf("Score = %g want %g", got, want)
	}
}

func TestScore_fullWeights(t *testing.T) {
	q := 10.0
	s := 10.0
	m := catalog.Model{ID: "a", QualityScore: &q, SpeedScore: &s}
	got := rank.Score(m, 1.0, rank.DefaultWeights)
	want := 0.5*1.0 + 0.3*1.0 + 0.2*1.0
	if got != want {
		t.Fatalf("Score = %g want %g", got, want)
	}
}

func TestRank_descending(t *testing.T) {
	qLow := 4.0
	qHigh := 9.0
	sMid := 5.0
	a := catalog.Model{ID: "a", QualityScore: &qLow, SpeedScore: &sMid}
	b := catalog.Model{ID: "b", QualityScore: &qHigh, SpeedScore: &sMid}
	cands := []rank.Candidate{
		{Model: a, Fit: 0.5},
		{Model: b, Fit: 0.5},
	}
	ranked := rank.Rank(cands, rank.DefaultWeights)
	if len(ranked) != 2 {
		t.Fatal(len(ranked))
	}
	if ranked[0].Model.ID != "b" || ranked[1].Model.ID != "a" {
		t.Fatalf("order: %#v", ranked)
	}
	if ranked[0].Score <= ranked[1].Score {
		t.Fatal("expected descending scores")
	}
}

func TestRank_tieBreakStableID(t *testing.T) {
	q := 5.0
	m1 := catalog.Model{ID: "m1", QualityScore: &q}
	m2 := catalog.Model{ID: "m2", QualityScore: &q}
	cands := []rank.Candidate{{Model: m2, Fit: 0.5}, {Model: m1, Fit: 0.5}}
	ranked := rank.Rank(cands, rank.DefaultWeights)
	if ranked[0].Model.ID != "m1" || ranked[1].Model.ID != "m2" {
		t.Fatalf("tie-break by ID: %#v", ranked)
	}
}
