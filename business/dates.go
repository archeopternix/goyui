package business

import (
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"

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
func DateField(label string, value yui.Value[Date], onChange func(Date)) yui.Component {
	return dateField(label, value, ParseDate, onChange)
}

func dateField(label string, value yui.Value[Date], parse func(string) (Date, error), onChange func(Date)) yui.Component {
	field := yui.TypedTextField(label, value, Date.String, parse, onChange).Placeholder("YYYY-MM-DD")
	panel := yui.NewRegion(nil)
	problem := yui.NewValue("")
	choose := func(date Date) {
		valid, err := parse(date.String())
		if err != nil {
			problem.Set(err.Error())
			return
		}
		value.Set(valid)
		field.SetText(valid.String())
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
		head := yui.Row().Gap(8).Children(yui.Button("Previous month").Small().OnClick(func() { show(first.AddDate(0, -1, 0)) }),
			yui.Text(first.Format("January 2006")).Bold(),
			yui.Button("Next month").Small().OnClick(func() { show(first.AddDate(0, 1, 0)) }))
		var days []yui.Component
		for _, name := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
			days = append(days, yui.Text(name))
		}
		for i := 0; i < (int(first.Weekday())+6)%7; i++ {
			days = append(days, yui.Text(""))
		}
		for day := first; day.Month() == first.Month(); day = day.AddDate(0, 0, 1) {
			date := Date{iso: day.Format(time.DateOnly)}
			days = append(days, yui.Button(fmt.Sprint(day.Day())).Small().OnClick(func() { choose(date) }))
		}
		_ = panel.Replace(yui.Panel().Gap(8).Children(head, yui.Grid(7).Gap(3).Children(days...),
			yui.Button("Close calendar").Small().OnClick(func() { _ = panel.Replace(nil) })))
	}
	open := func() {
		month, err := time.Parse(time.DateOnly, value.Get().String())
		if err != nil {
			month = time.Now()
		}
		problem.Set("")
		show(month)
	}
	return yui.Column().Gap(6).Children(field, yui.Row().Gap(5).Children(yui.Button("Choose date").Secondary().Small().OnClick(open),
		yui.Button("Clear date").TextOnly().Small().OnClick(func() { choose(Date{}) })), yui.BoundLabel(problem), panel)
}

// DateRange is an inclusive range. Either date can be unset for an open bound.
type DateRange struct{ Start, End Date }

// DateRangeField edits two date-only bounds and validates their order.
func DateRangeField(label string, value yui.Value[DateRange], onChange func(DateRange)) yui.Component {
	start, end := yui.NewValue(value.Get().Start), yui.NewValue(value.Get().End)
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
	content := yui.Column().Gap(6).Children(yui.Text(label).Bold(), yui.Grid(2).Gap(8).Children(
		dateField("Start date", start, func(s string) (Date, error) { return parse(s, true) }, func(Date) { change() }),
		dateField("End date", end, func(s string) (Date, error) { return parse(s, false) }, func(Date) { change() })))
	return widgetutil.Watch(content, value, func(next DateRange) {
		if !updating {
			start.Set(next.Start)
			end.Set(next.End)
		}
	})
}
