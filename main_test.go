package main

import "testing"

func TestStats(t *testing.T) {
	m, sd := stats([]float64{1, 1, 1})
	if m != 1.0 || sd != 0.0 {
		t.Fatalf("got mean=%v sd=%v", m, sd)
	}
}

func TestStatsVaried(t *testing.T) {
	m, sd := stats([]float64{1, 2, 3})
	if m != 2.0 {
		t.Fatalf("got mean=%v", m)
	}
	if sd <= 0 {
		t.Fatalf("expected positive sd, got %v", sd)
	}
}
