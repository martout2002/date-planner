package service

import (
	"context"
	"testing"
)

func TestFitToBudgetRespectsLimits(t *testing.T) {
	stops := fitToBudget(Params{DurationHours: 2, Budget: 40}, pool)
	minutes, cost := 0, 0
	for _, s := range stops {
		minutes += s.DurationMinutes
		cost += s.CostPerCouple
	}
	if minutes > 120 {
		t.Fatalf("minutes %d exceed 120", minutes)
	}
	if cost > 40 {
		t.Fatalf("cost %d exceeds budget 40", cost)
	}
	if len(stops) == 0 {
		t.Fatal("expected at least one stop")
	}
}

func TestMockGeneratorEmitsAndSummarizes(t *testing.T) {
	g := &MockGenerator{Delay: 0}
	var got []Stop
	sum, err := g.Generate(context.Background(), Params{DurationHours: 8, Budget: 400}, func(s Stop) error {
		got = append(got, s)
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sum.StopCount != len(got) {
		t.Fatalf("summary count %d != emitted %d", sum.StopCount, len(got))
	}
	for i, s := range got {
		if s.Order != i+1 {
			t.Fatalf("stop %d has order %d", i, s.Order)
		}
	}
}
