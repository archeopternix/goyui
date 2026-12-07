package main

import (
	"fmt"
	"strings"
	"time"

	yui "github.com/archeopternix/goyui"
)

const eventLimit = 1000
const refreshInterval = 100 * time.Millisecond

type eventRecord struct {
	when              time.Time
	sequence          uint64
	page, id, action  string
	payload, severity string
}

func (r eventRecord) text() string {
	return fmt.Sprintf("%s  #%d  %s  %s  %s.%s  %s", r.when.Format("15:04:05.000"), r.sequence,
		r.severity, r.page, r.id, r.action, r.payload)
}

type eventMonitor struct {
	studio             *studio
	ring               [eventLimit]eventRecord
	head, size         int
	sequence, selected uint64
	visible, paused    bool
	refreshPending     bool
	lastRefresh        time.Time
	filter             yui.Value[string]
	pauseLabel         yui.Value[string]
	severity           yui.Value[int]
	count, selectedRow yui.Value[int]
	rows               yui.Value[[]string]
	display            []eventRecord
}

func newEventMonitor(s *studio) *eventMonitor {
	return &eventMonitor{studio: s, filter: yui.NewValue(""), pauseLabel: yui.NewValue("Pause"), severity: yui.NewValue(0),
		count: yui.NewValue(0), rows: yui.NewValue[[]string](nil), selectedRow: yui.NewValue(-1)}
}

func (e *eventMonitor) record(page, id, action, payload, severity string) {
	e.sequence++
	e.ring[e.head] = eventRecord{time.Now(), e.sequence, page, id, action, payload, severity}
	e.head = (e.head + 1) % len(e.ring)
	e.size = min(len(e.ring), e.size+1)
	e.count.Set(e.size)
	e.queueRefresh()
}

func (e *eventMonitor) queueRefresh() {
	if !e.visible || e.paused || e.refreshPending {
		return
	}
	delay := time.Until(e.lastRefresh.Add(refreshInterval))
	if delay <= 0 {
		e.refresh()
		return
	}
	e.refreshPending = true
	time.AfterFunc(delay, func() {
		_ = e.studio.app.Post(e.studio.ctx, func() {
			e.refreshPending = false
			if e.visible && !e.paused {
				e.refresh()
			}
		})
	})
}

func (e *eventMonitor) refresh() {
	e.lastRefresh = time.Now()
	query := strings.ToLower(strings.TrimSpace(e.filter.Get()))
	severity := []string{"", "Info", "Warning", "Error"}[e.severity.Get()]
	e.display = e.display[:0]
	selection := -1
	for i := 1; i <= e.size; i++ {
		r := e.ring[(e.head+len(e.ring)-i)%len(e.ring)]
		if !strings.Contains(strings.ToLower(r.id), query) || (severity != "" && r.severity != severity) {
			continue
		}
		if r.sequence == e.selected {
			selection = len(e.display)
		}
		e.display = append(e.display, r)
	}
	rows := make([]string, len(e.display))
	for i, record := range e.display {
		rows[i] = record.text()
	}
	e.rows.Set(rows)
	e.selectedRow.Set(selection)
}

func (e *eventMonitor) clear() {
	e.size, e.head, e.selected = 0, 0, 0
	clear(e.ring[:])
	e.count.Set(0)
	e.refresh()
}

func (s *studio) toggleMonitor() {
	e := s.events
	e.visible = !e.visible
	if e.visible {
		s.replace(s.monitor, e.panel())
		e.queueRefresh()
	} else {
		s.replace(s.monitor, nil)
	}
}

func (e *eventMonitor) panel() yui.Component {
	s := e.studio
	rows := yui.List(e.rows, e.selectedRow, 25, func(index int) {
		if index >= 0 && index < len(e.display) {
			e.selected = e.display[index].sequence
		}
	})
	pause := action("Pause", func() {
		e.paused = !e.paused
		if e.paused {
			e.pauseLabel.Set("Resume")
		} else {
			e.pauseLabel.Set("Pause")
		}
		e.queueRefresh()
	}).BindText(e.pauseLabel)
	controls := yui.Row().Gap(8).Align(yui.Center).Children(label("Event monitor"),
		frame(145, 0, yui.TextField("Filter event widget ID").HideLabel().Bind(e.filter).Placeholder("Filter widget ID").
			OnChange(func(string) { e.queueRefresh() })),
		yui.DropdownWith("", "Event severity", []string{"All levels", "Info", "Warning", "Error"}, e.severity, func(int, string) { e.queueRefresh() }),
		pause, action("Clear", e.clear), action("Copy selected", func() {
			index := e.selectedRow.Get()
			if index < 0 || index >= len(e.display) {
				s.message.Set("Select an event to copy.")
				return
			}
			if err := s.app.CopyText(e.display[index].text()); err != nil {
				s.message.Set(err.Error())
				return
			}
			s.message.Set("Event copied.")
		}))
	return yui.Box(yui.BoxStyle{Gap: 5, PaddingX: 12, PaddingY: 8, Surface: yui.Raised, Align: yui.Stretch}, controls, frame(0, 104, yui.Outline(rows)))
}
