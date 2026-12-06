package yui

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Date is a Gregorian calendar date with no time or time zone. Zero means unset.
type Date struct{ iso string }

// ParseDate parses YYYY-MM-DD or an empty optional date.
func ParseDate(text string) (Date, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Date{}, nil
	}
	day, err := time.Parse(time.DateOnly, text)
	if err != nil || day.Year() < 1 {
		return Date{}, errors.New("enter a date as YYYY-MM-DD")
	}
	return Date{iso: day.Format(time.DateOnly)}, nil
}

// String returns YYYY-MM-DD, or an empty string for an unset date.
func (d Date) String() string { return d.iso }

// DateField supports date-only text editing and calendar selection.
func DateField(label string, value Value[Date], onChange func(Date)) Component {
	return dateField(label, value, ParseDate, onChange)
}

func dateField(label string, value Value[Date], parse func(string) (Date, error), onChange func(Date)) Component {
	field := typedField(label, value, Date.String, parse, onChange).Placeholder("YYYY-MM-DD")
	panel := NewRegion(nil)
	problem := NewValue("")
	choose := func(date Date) {
		valid, err := parse(date.String())
		if err != nil {
			problem.Set(err.Error())
			return
		}
		value.Set(valid)
		field.spec.value.Set(valid.String())
		problem.Set("")
		_ = panel.Replace(nil)
		if onChange != nil {
			onChange(valid)
		}
	}
	var show func(time.Time)
	show = func(month time.Time) {
		if month.Year() < 1 || month.Year() > 9999 {
			return
		}
		first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
		head := Row().Gap(8).Children(Button("Previous month").Small().OnClick(func() { show(first.AddDate(0, -1, 0)) }),
			Text(first.Format("January 2006")).Bold(),
			Button("Next month").Small().OnClick(func() { show(first.AddDate(0, 1, 0)) }))
		var days []Component
		for _, name := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
			days = append(days, Text(name))
		}
		for i := 0; i < (int(first.Weekday())+6)%7; i++ {
			days = append(days, Text(""))
		}
		for day := first; day.Month() == first.Month(); day = day.AddDate(0, 0, 1) {
			date := Date{iso: day.Format(time.DateOnly)}
			days = append(days, Button(fmt.Sprint(day.Day())).Small().OnClick(func() { choose(date) }))
		}
		_ = panel.Replace(Panel().Gap(8).Children(head, Grid(7).Gap(3).Children(days...),
			Button("Close calendar").Small().OnClick(func() { _ = panel.Replace(nil) })))
	}
	open := func() {
		month, err := time.Parse(time.DateOnly, value.Get().String())
		if err != nil {
			month = time.Now()
		}
		problem.Set("")
		show(month)
	}
	return Column().Gap(6).Children(field, Row().Gap(5).Children(Button("Choose date").Secondary().Small().OnClick(open),
		Button("Clear date").TextOnly().Small().OnClick(func() { choose(Date{}) })), BoundLabel(problem), panel)
}

// DateRange is an inclusive range. Either date can be unset for an open bound.
type DateRange struct{ Start, End Date }

// DateRangeField edits two date-only bounds and validates their order.
func DateRangeField(label string, value Value[DateRange], onChange func(DateRange)) Component {
	start, end := NewValue(value.Get().Start), NewValue(value.Get().End)
	parse := func(text string, first bool) (Date, error) {
		date, err := ParseDate(text)
		if err != nil {
			return Date{}, err
		}
		other := value.Get().Start
		if first {
			other = value.Get().End
		}
		if date.iso != "" && other.iso != "" && ((first && date.iso > other.iso) || (!first && date.iso < other.iso)) {
			return Date{}, errors.New("start date must be on or before end date")
		}
		return date, nil
	}
	var updating bool
	change := func() {
		rangeValue := DateRange{Start: start.Get(), End: end.Get()}
		if rangeValue == value.Get() {
			return
		}
		updating = true
		value.Set(rangeValue)
		updating = false
		if onChange != nil {
			onChange(rangeValue)
		}
	}
	content := Column().Gap(6).Children(Text(label).Bold(), Grid(2).Gap(8).Children(
		dateField("Start date", start, func(s string) (Date, error) { return parse(s, true) }, func(Date) { change() }),
		dateField("End date", end, func(s string) (Date, error) { return parse(s, false) }, func(Date) { change() })))
	return observeComponent(content, value, func(next DateRange) {
		if !updating {
			start.Set(next.Start)
			end.Set(next.End)
		}
	})
}
