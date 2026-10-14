package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Schedule struct {
	Minute  uint64
	Hour    uint64
	Dom     uint64
	Month   uint64
	Dow     uint64
	DomStar bool
	DowStar bool
}

type Run struct {
	Time      time.Time
	Ambiguous bool
}

var monthNames = map[string]int{"JAN": 1, "FEB": 2, "MAR": 3, "APR": 4, "MAY": 5, "JUN": 6, "JUL": 7, "AUG": 8, "SEP": 9, "OCT": 10, "NOV": 11, "DEC": 12}
var dowNames = map[string]int{"SUN": 0, "MON": 1, "TUE": 2, "WED": 3, "THU": 4, "FRI": 5, "SAT": 6}

var aliases = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

func ParseSchedule(expr string) (*Schedule, error) {
	fields := strings.Fields(strings.TrimSpace(expr))
	if len(fields) == 1 {
		if expanded, ok := aliases[strings.ToLower(fields[0])]; ok {
			fields = strings.Fields(expanded)
		}
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields (minute hour day-of-month month day-of-week), got %d", len(fields))
	}
	s := &Schedule{}
	var err error
	if s.Minute, err = parseField(fields[0], 0, 59, nil); err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	if s.Hour, err = parseField(fields[1], 0, 23, nil); err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	if s.Dom, err = parseField(fields[2], 1, 31, nil); err != nil {
		return nil, fmt.Errorf("day-of-month: %w", err)
	}
	if s.Month, err = parseField(fields[3], 1, 12, monthNames); err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	if s.Dow, err = parseField(fields[4], 0, 7, dowNames); err != nil {
		return nil, fmt.Errorf("day-of-week: %w", err)
	}
	if s.Dow&(uint64(1)<<7) != 0 {
		s.Dow |= uint64(1)
		s.Dow &^= uint64(1) << 7
	}
	s.DomStar = fields[2] == "*" || strings.HasPrefix(fields[2], "*/")
	s.DowStar = fields[4] == "*" || strings.HasPrefix(fields[4], "*/")
	return s, nil
}

func parseField(field string, min, max int, names map[string]int) (uint64, error) {
	var bits uint64
	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return 0, fmt.Errorf("empty list item")
		}
		step := 1
		rangePart := part
		if slash := strings.IndexByte(part, '/'); slash >= 0 {
			rangePart = part[:slash]
			n, err := strconv.Atoi(part[slash+1:])
			if err != nil || n < 1 || n > max-min+1 {
				return 0, fmt.Errorf("invalid step in %q", part)
			}
			step = n
		}
		var lo, hi int
		if rangePart == "*" {
			lo, hi = min, max
		} else if dash := strings.IndexByte(rangePart, '-'); dash > 0 {
			a, err := parseValue(rangePart[:dash], names)
			if err != nil {
				return 0, err
			}
			b, err := parseValue(rangePart[dash+1:], names)
			if err != nil {
				return 0, err
			}
			lo, hi = a, b
		} else {
			v, err := parseValue(rangePart, names)
			if err != nil {
				return 0, err
			}
			lo, hi = v, v
			if step > 1 {
				hi = max
			}
		}
		if lo < min || hi > max || lo > hi {
			return 0, fmt.Errorf("value out of range %d-%d in %q", min, max, rangePart)
		}
		for v := lo; v <= hi; v += step {
			bits |= uint64(1) << uint(v)
		}
	}
	if bits == 0 {
		return 0, fmt.Errorf("no values matched")
	}
	return bits, nil
}

func parseValue(tok string, names map[string]int) (int, error) {
	if v, err := strconv.Atoi(tok); err == nil {
		return v, nil
	}
	if names != nil {
		if v, ok := names[strings.ToUpper(tok)]; ok {
			return v, nil
		}
	}
	return 0, fmt.Errorf("invalid value %q", tok)
}

func (s *Schedule) Matches(t time.Time) bool {
	if s.Minute&(uint64(1)<<uint(t.Minute())) == 0 {
		return false
	}
	if s.Hour&(uint64(1)<<uint(t.Hour())) == 0 {
		return false
	}
	if s.Month&(uint64(1)<<uint(t.Month())) == 0 {
		return false
	}
	domOK := s.Dom&(uint64(1)<<uint(t.Day())) != 0
	dowOK := s.Dow&(uint64(1)<<uint(t.Weekday())) != 0
	switch {
	case s.DomStar && s.DowStar:
		return true
	case s.DomStar:
		return dowOK
	case s.DowStar:
		return domOK
	default:
		return domOK || dowOK
	}
}

func (s *Schedule) Next(after time.Time, loc *time.Location, count int) []Run {
	runs := make([]Run, 0, count)
	t := after.In(loc).Truncate(time.Minute).Add(time.Minute)
	limit := after.AddDate(5, 0, 0)
	for len(runs) < count && t.Before(limit) {
		local := t.In(loc)
		if s.Matches(local) {
			runs = append(runs, Run{Time: local, Ambiguous: isAmbiguous(local, loc)})
		}
		t = t.Add(time.Minute)
	}
	return runs
}

func isAmbiguous(t time.Time, loc *time.Location) bool {
	prev := t.Add(-time.Hour).In(loc)
	return prev.Year() == t.Year() && prev.Month() == t.Month() && prev.Day() == t.Day() &&
		prev.Hour() == t.Hour() && prev.Minute() == t.Minute()
}
