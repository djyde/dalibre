package app

import "testing"

func TestEditStateSeriesIndex(t *testing.T) {
	for _, idx := range []float64{0, 0.5, 1, 1.25, 10} {
		e := editState{series: "Saga", seriesIndex: seriesIndex(idx)}
		if got := e.metadata().SeriesIndex; got != idx {
			t.Errorf("series index %v is saved as %v", idx, got)
		}
	}
	e := editState{series: "Saga"}
	if got := e.metadata().SeriesIndex; got != 1 {
		t.Errorf("an empty series number is saved as %v, want 1", got)
	}
}
