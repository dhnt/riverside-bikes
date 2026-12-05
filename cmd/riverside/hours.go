package main

import (
	"fmt"
	"strings"
	"time"
)

// Opening hours: each entry's days is one day name (Mon..Sun) or a range
// A-B that runs forward through the week and may wrap (Sun-Mon is Sunday
// and Monday). A day is open when an entry without "closed": true names
// it, and closed otherwise.
var dayNames = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

func dayIndex(name string) (int, bool) {
	name = strings.TrimSpace(name)
	for i, n := range dayNames {
		if name == n {
			return i, true
		}
	}
	return 0, false
}

// parseDays returns the weekday indexes (Mon=0..Sun=6) named by a days
// spec: a single day or a forward range that may wrap.
func parseDays(spec string) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, fmt.Errorf("empty days")
	}
	if strings.Contains(spec, "-") {
		parts := strings.Split(spec, "-")
		if len(parts) != 2 {
			return nil, fmt.Errorf("bad days %q", spec)
		}
		start, ok := dayIndex(parts[0])
		if !ok {
			return nil, fmt.Errorf("bad day %q", strings.TrimSpace(parts[0]))
		}
		end, ok := dayIndex(parts[1])
		if !ok {
			return nil, fmt.Errorf("bad day %q", strings.TrimSpace(parts[1]))
		}
		var days []int
		for cur := start; ; cur = (cur + 1) % 7 {
			days = append(days, cur)
			if cur == end {
				break
			}
		}
		return days, nil
	}
	idx, ok := dayIndex(spec)
	if !ok {
		return nil, fmt.Errorf("bad day %q", spec)
	}
	return []int{idx}, nil
}

// openWeekdays marks which weekdays (Mon=0..Sun=6) are open.
func openWeekdays(hours []Hour) [7]bool {
	var open [7]bool
	for _, h := range hours {
		if h.Closed {
			continue
		}
		days, err := parseDays(h.Days)
		if err != nil {
			continue
		}
		for _, d := range days {
			open[d] = true
		}
	}
	return open
}

func weekdayIndex(wd time.Weekday) int {
	// Go: Sunday=0..Saturday=6. Ours: Monday=0..Sunday=6.
	return (int(wd) + 6) % 7
}

func isOpenDay(hours []Hour, day time.Time) bool {
	return openWeekdays(hours)[weekdayIndex(day.Weekday())]
}

// nextOpenDay returns the first open day after day (date only), searching
// one full week since the hours repeat weekly.
func nextOpenDay(hours []Hour, day time.Time) (time.Time, bool) {
	open := openWeekdays(hours)
	y, m, d := day.Date()
	base := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	for i := 1; i <= 7; i++ {
		cand := base.AddDate(0, 0, i)
		if open[weekdayIndex(cand.Weekday())] {
			return cand, true
		}
	}
	return time.Time{}, false
}

// checkBookingDay refuses a booking on a closed day, naming the next open
// day. It returns nil when the day is open.
func checkBookingDay(hours []Hour, dayStr string) error {
	day, err := time.Parse("2006-01-02", dayStr)
	if err != nil {
		return fmt.Errorf("bad day %s", dayStr)
	}
	if isOpenDay(hours, day) {
		return nil
	}
	if next, ok := nextOpenDay(hours, day); ok {
		return fmt.Errorf("the shop is closed on %s; the next open day is %s",
			dayStr, next.Format("2006-01-02"))
	}
	return fmt.Errorf("the shop is closed on %s", dayStr)
}
