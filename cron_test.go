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

func TestSpringForwardGap(t *testing.T) {
	loc := mustLoc(t, "America/New_York")
	s, err := ParseSchedule("30 2 * * *")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 3, 7, 12, 0, 0, 0, loc)
	runs := s.Next(base, loc, 2)
	if len(runs) != 2 {
		t.Fatalf("got %d runs", len(runs))
	}
	if got := runs[0].Time.Format("2006-01-02 15:04"); got != "2026-03-09 02:30" {
		t.Fatalf("expected 02:30 to be skipped on Mar 8, got %s", got)
	}
	if got := runs[1].Time.Format("2006-01-02 15:04"); got != "2026-03-10 02:30" {
		t.Fatalf("second run = %s", got)
	}
}

func TestFallBackFold(t *testing.T) {
	loc := mustLoc(t, "America/New_York")
	s, err := ParseSchedule("30 1 * * *")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 10, 31, 12, 0, 0, 0, loc)
	runs := s.Next(base, loc, 3)
	if len(runs) != 3 {
		t.Fatalf("got %d runs", len(runs))
	}
	if runs[0].Ambiguous {
		t.Fatal("first 01:30 should not be marked ambiguous")
	}
	if !runs[1].Ambiguous {
		t.Fatal("second 01:30 across fall-back should be marked ambiguous")
	}
	_, off0 := runs[0].Time.Zone()
	_, off1 := runs[1].Time.Zone()
	if off0 == off1 {
		t.Fatalf("expected different UTC offsets, both %d", off0)
	}
	if got := runs[2].Time.Format("2006-01-02 15:04"); got != "2026-11-02 01:30" {
		t.Fatalf("third run = %s", got)
	}
}

func TestAliasesAndNames(t *testing.T) {
	daily, err := ParseSchedule("@daily")
	if err != nil {
		t.Fatal(err)
	}
	if daily.Minute != 1 || daily.Hour != 1 {
		t.Fatal("@daily should mean 00:00 every day")
	}
	weekday, err := ParseSchedule("0 9 * JAN-MAR MON-FRI")
	if err != nil {
		t.Fatal(err)
	}
	jan := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	apr := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	sat := time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC)
	if !weekday.Matches(jan) || weekday.Matches(apr) || weekday.Matches(sat) {
		t.Fatal("month or weekday name range broken")
	}
	for _, bad := range []string{"", "* * * *", "60 * * * *", "* 24 * * *", "* * 0 * *", "* * * 13 *", "* * * * FUN", "*/0 * * * *", "1,,2 * * * *"} {
		if _, err := ParseSchedule(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestSundaySevenFoldsToZero(t *testing.T) {
	s, err := ParseSchedule("0 6 * * 7")
	if err != nil {
		t.Fatal(err)
	}
	sunday := time.Date(2026, 5, 3, 6, 0, 0, 0, time.UTC)
	monday := time.Date(2026, 5, 4, 6, 0, 0, 0, time.UTC)
	if !s.Matches(sunday) || s.Matches(monday) {
		t.Fatal("dow 7 should behave as Sunday (0)")
	}
	if s.Dow&(uint64(1)<<7) != 0 {
		t.Fatal("bit 7 should be cleared after folding")
	}
}

func TestSingleValueWithStepExtendsToMax(t *testing.T) {
	mask, err := parseField("5/20", 0, 59, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bitSet(mask, 5) || !bitSet(mask, 25) || !bitSet(mask, 45) || bitSet(mask, 0) {
		t.Fatal("5/20 should yield 5, 25, 45")
	}
}

func TestImpossibleDateReturnsEmpty(t *testing.T) {
	s, err := ParseSchedule("0 0 30 2 *")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	runs := s.Next(start, time.UTC, 1)
	if len(runs) != 0 {
		t.Fatalf("expected no runs for February 30, got %v", runs)
	}
}
