package mcpserver

import (
	"errors"
	"fmt"
	"time"
)

// parseMoment reads RFC 3339, or a date in the user's zone. An empty value is a
// zero time.
func parseMoment(name, value string, zone *time.Location) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at, nil
	}
	if at, err := time.ParseInLocation(time.DateOnly, value, zone); err == nil {
		return at, nil
	}
	return time.Time{}, fmt.Errorf("%s must be RFC 3339 or YYYY-MM-DD, not %q", name, value)
}

// eventTimes is when an event happens, as calendar_create_event and
// calendar_update_event take it. A nil start or end was not given. zone is set
// when a timezone was.
type eventTimes struct {
	start, end *time.Time
	allDay     bool
	zone       *time.Location
}

func readEventTimes(start, end, timezone, date, endDate string) (eventTimes, error) {
	var times eventTimes
	switch {
	case (start != "" || end != "") && date != "":
		return times, errors.New("give start and end, or date, not both")
	case endDate != "" && date == "":
		return times, errors.New("end_date needs a date")
	}
	if timezone != "" {
		zone, err := loadZone(timezone)
		if err != nil {
			return times, err
		}
		times.zone = zone
	}
	if date != "" {
		first, afterLast, err := allDayRange(date, endDate)
		if err != nil {
			return times, err
		}
		times.start, times.end, times.allDay = &first, &afterLast, true
		return times, nil
	}
	for _, field := range []struct {
		name, value string
		into        **time.Time
	}{{"start", start, &times.start}, {"end", end, &times.end}} {
		if field.value == "" {
			continue
		}
		at, err := parseEventTime(field.name, field.value, times.zone)
		if err != nil {
			return times, err
		}
		*field.into = &at
	}
	return times, nil
}

// allDayRange returns the first day and the day after the last, as iCalendar
// wants it.
func allDayRange(first, last string) (time.Time, time.Time, error) {
	start, err := time.Parse(time.DateOnly, first)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("date must be YYYY-MM-DD, not %q", first)
	}
	if last == "" {
		return start, start.AddDate(0, 0, 1), nil
	}
	end, err := time.Parse(time.DateOnly, last)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("end_date must be YYYY-MM-DD, not %q", last)
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, errors.New("end_date is before date")
	}
	return start, end.AddDate(0, 0, 1), nil
}

// parseEventTime reads RFC 3339, or a local time in zone. It won't assume a
// zone for a local time, as a wrong guess puts the event at the wrong hour with
// nothing to show for it.
func parseEventTime(name, value string, zone *time.Location) (time.Time, error) {
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at, nil
	}
	if zone == nil {
		return time.Time{}, fmt.Errorf("%s %q needs an offset, or a timezone alongside it", name, value)
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if at, err := time.ParseInLocation(layout, value, zone); err == nil {
			return at, nil
		}
	}
	return time.Time{}, fmt.Errorf("%s must be RFC 3339 or a local time such as 2026-11-10T09:00, not %q", name, value)
}

// loadZone refuses "Local", which Go accepts as the machine's zone but which
// names no zone an event could be kept in.
func loadZone(zone string) (*time.Location, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil || zone == "Local" {
		return nil, fmt.Errorf("%q is not a known time zone", zone)
	}
	return loc, nil
}
