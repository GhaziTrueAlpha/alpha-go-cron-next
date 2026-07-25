package main

import (
	"testing"
	"time"
)

func mustLoc(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	return loc
}

func bitSet(mask uint64, v int) bool {
	return mask&(uint64(1)<<uint(v)) != 0
}

func TestParseFieldRangesAndSteps(t *testing.T) {
	mask, err := parseField("*/15", 0, 59, nil)
	if err != nil {
		t.Fatal(err)
	}
	for m := 0; m < 60; m++ {
		want := m == 0 || m == 15 || m == 30 || m == 45
		if bitSet(mask, m) != want {
			t.Fatalf("minute %d: got %v want %v", m, bitSet(mask, m), want)
		}
	}
	if _, err := parseField("61", 0, 59, nil); err == nil {
		t.Fatal("expected range error for minute 61")
	}
	if _, err := parseField("*/0", 0, 59, nil); err == nil {
		t.Fatal("expected step error for zero step")
	}
	if _, err := parseField("5-2", 0, 59, nil); err == nil {
		t.Fatal("expected error for inverted range")
	}
}

func TestDayOfMonthOrDayOfWeek(t *testing.T) {
	s, err := ParseSchedule("30 8 1 * MON")
	if err != nil {
		t.Fatal(err)
	}
	hitMonday := time.Date(2026, 6, 8, 8, 30, 0, 0, time.UTC)
	hitFirst := time.Date(2026, 7, 1, 8, 30, 0, 0, time.UTC)
	miss := time.Date(2026, 7, 2, 8, 30, 0, 0, time.UTC)
	if !s.Matches(hitMonday) || !s.Matches(hitFirst) || s.Matches(miss) {
		t.Fatal("vixie OR day semantics broken")
	}
}

func TestNextSkipsAndCount(t *testing.T) {
	s, err := ParseSchedule("*/20 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 1, 2, 10, 5, 30, 0, time.UTC)
	runs := s.Next(base, time.UTC, 3)
	want := []string{"2026-01-02T10:20:00Z", "2026-01-02T10:40:00Z", "2026-01-02T11:00:00Z"}
	if len(runs) != 3 {
		t.Fatalf("got %d runs", len(runs))
	}
	for i, r := range runs {
		if got := r.Time.UTC().Format(time.RFC3339); got != want[i] {
			t.Fatalf("run %d = %s want %s", i, got, want[i])
		}
	}
}
