package main

import (
	"reflect"
	"testing"
	"time"
)

func TestParseDaysSingle(t *testing.T) {
	days, err := parseDays("Sat")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{5}; !reflect.DeepEqual(days, want) {
		t.Errorf("parseDays(Sat) = %v, want %v", days, want)
	}
}

func TestParseDaysRange(t *testing.T) {
	days, err := parseDays("Tue-Fri")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 2, 3, 4}; !reflect.DeepEqual(days, want) {
		t.Errorf("parseDays(Tue-Fri) = %v, want %v", days, want)
	}
}

func TestParseDaysWrappingRange(t *testing.T) {
	days, err := parseDays("Sun-Mon")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{6, 0}; !reflect.DeepEqual(days, want) {
		t.Errorf("parseDays(Sun-Mon) = %v, want %v", days, want)
	}
	days, err = parseDays("Sat-Mon")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{5, 6, 0}; !reflect.DeepEqual(days, want) {
		t.Errorf("parseDays(Sat-Mon) = %v, want %v", days, want)
	}
}

func TestParseDaysBad(t *testing.T) {
	if _, err := parseDays("Funday"); err == nil {
		t.Error("parseDays(Funday) should error")
	}
	if _, err := parseDays("Mon-Funday"); err == nil {
		t.Error("parseDays(Mon-Funday) should error")
	}
	if _, err := parseDays(""); err == nil {
		t.Error("parseDays(empty) should error")
	}
}

// The example shop: Tue-Fri and Sat open, Sun-Mon closed.
func exampleHours() []Hour {
	return []Hour{
		{Days: "Tue-Fri", Open: "09:00", Close: "18:00"},
		{Days: "Sat", Open: "09:00", Close: "17:00"},
		{Days: "Sun-Mon", Closed: true},
	}
}

func TestOpenWeekdaysClosedEntry(t *testing.T) {
	open := openWeekdays(exampleHours())
	// Mon=0..Sun=6: Tue,Wed,Thu,Fri,Sat open; Sun,Mon closed.
	want := [7]bool{false, true, true, true, true, true, false}
	if open != want {
		t.Errorf("openWeekdays = %v, want %v", open, want)
	}
}

func TestOpenWeekdaysOpenEntryWins(t *testing.T) {
	// A day is open when an entry without closed names it.
	hours := []Hour{
		{Days: "Sun", Closed: true},
		{Days: "Sun", Open: "09:00", Close: "12:00"},
	}
	open := openWeekdays(hours)
	if !open[6] {
		t.Error("Sunday should be open when a non-closed entry names it")
	}
}

func mustDay(t *testing.T, s string) time.Time {
	t.Helper()
	day, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	return day
}

func TestNextOpenDay(t *testing.T) {
	hours := exampleHours()
	cases := []struct {
		from string
		want string
	}{
		{"2099-06-07", "2099-06-09"}, // Sunday -> Tuesday (Monday also closed)
		{"2099-06-08", "2099-06-09"}, // Monday -> Tuesday
		{"2099-06-06", "2099-06-09"}, // Saturday -> Tuesday
		{"2099-06-03", "2099-06-04"}, // Wednesday -> Thursday
	}
	for _, c := range cases {
		got, ok := nextOpenDay(hours, mustDay(t, c.from))
		if !ok {
			t.Errorf("nextOpenDay(%s): not found", c.from)
			continue
		}
		if got.Format("2006-01-02") != c.want {
			t.Errorf("nextOpenDay(%s) = %s, want %s", c.from, got.Format("2006-01-02"), c.want)
		}
	}
}

func TestNextOpenDayNoneOpen(t *testing.T) {
	if _, ok := nextOpenDay(nil, mustDay(t, "2099-06-07")); ok {
		t.Error("nextOpenDay with no hours should not find a day")
	}
	hours := []Hour{{Days: "Sun-Mon", Closed: true}}
	if _, ok := nextOpenDay(hours, mustDay(t, "2099-06-07")); ok {
		t.Error("nextOpenDay with only closed entries should not find a day")
	}
}

func TestCheckBookingDay(t *testing.T) {
	hours := exampleHours()
	if err := checkBookingDay(hours, "2099-06-03"); err != nil {
		t.Errorf("open day should be bookable, got %v", err)
	}
	err := checkBookingDay(hours, "2099-06-07")
	if err == nil {
		t.Fatal("closed day should be refused")
	}
	want := "the shop is closed on 2099-06-07; the next open day is 2099-06-09"
	if err.Error() != want {
		t.Errorf("checkBookingDay(closed) = %q, want %q", err.Error(), want)
	}
	if err := checkBookingDay(hours, "2099-06-08"); err == nil ||
		err.Error() != "the shop is closed on 2099-06-08; the next open day is 2099-06-09" {
		t.Errorf("checkBookingDay(Monday) = %v", err)
	}
}

func TestSetDayHoursReplacesSingleDay(t *testing.T) {
	in := []Hour{
		{Days: "Tue-Fri", Open: "09:00", Close: "18:00"},
		{Days: "Sat", Closed: true},
		{Days: "Sun-Mon", Closed: true},
	}
	got, err := setDayHours(in, "Sat", "09:00", "17:00")
	if err != nil {
		t.Fatal(err)
	}
	want := []Hour{
		{Days: "Tue-Fri", Open: "09:00", Close: "18:00"},
		{Days: "Sat", Open: "09:00", Close: "17:00"},
		{Days: "Sun-Mon", Closed: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if !isOpenDay(got, time.Date(2099, 6, 6, 0, 0, 0, 0, time.UTC)) {
		t.Error("Saturday 2099-06-06 should be open")
	}
}

func TestSetDayHoursSplitsRange(t *testing.T) {
	in := []Hour{
		{Days: "Tue-Fri", Open: "09:00", Close: "18:00"},
		{Days: "Sun-Mon", Closed: true},
	}
	got, err := setDayHours(in, "Wed", "10:00", "16:00")
	if err != nil {
		t.Fatal(err)
	}
	want := []Hour{
		{Days: "Tue", Open: "09:00", Close: "18:00"},
		{Days: "Wed", Open: "10:00", Close: "16:00"},
		{Days: "Thu-Fri", Open: "09:00", Close: "18:00"},
		{Days: "Sun-Mon", Closed: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	got, err = setDayHours(in, "Mon", "09:00", "12:00")
	if err != nil {
		t.Fatal(err)
	}
	want = []Hour{
		{Days: "Tue-Fri", Open: "09:00", Close: "18:00"},
		{Days: "Sun", Closed: true},
		{Days: "Mon", Open: "09:00", Close: "12:00"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("wrapping split: got %+v, want %+v", got, want)
	}
}

func TestSetDayHoursAppendsUnnamedDay(t *testing.T) {
	in := []Hour{{Days: "Tue-Fri", Open: "09:00", Close: "18:00"}}
	got, err := setDayHours(in, "Sat", "09:00", "17:00")
	if err != nil {
		t.Fatal(err)
	}
	want := []Hour{in[0], {Days: "Sat", Open: "09:00", Close: "17:00"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSetDayHoursRefusesInvalid(t *testing.T) {
	in := []Hour{{Days: "Sat", Closed: true}}
	cases := [][3]string{
		{"Saturday", "09:00", "17:00"},
		{"Sat-Sun", "09:00", "17:00"},
		{"Sat", "09:00", "25:00"},
		{"Sat", "9:00", "17:00"},
		{"Sat", "09:60", "17:00"},
		{"Sat", "17:00", "09:00"},
		{"Sat", "09:00", "09:00"},
	}
	for _, c := range cases {
		if _, err := setDayHours(in, c[0], c[1], c[2]); err == nil {
			t.Errorf("setDayHours(%q, %q, %q) accepted, want refused", c[0], c[1], c[2])
		}
	}
}
