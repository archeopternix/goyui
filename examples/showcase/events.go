package main

import (
	"fmt"
	"strings"
	"time"

	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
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
	studio                   *studio
	ring                     [eventLimit]eventRecord
	head, size               int
	sequence, selected       uint64
	visible, paused          bool
	refreshPending           bool
	lastRefresh              time.Time
	filter                   yui.Value[string]
	pauseLabel               yui.Value[string]
	severity                 yui.Value[int]
	count, rows, selectedRow yui.Value[int]
	display                  []eventRecord
	list                     *listview.Widget
}

func newEventMonitor(s *studio) *eventMonitor {
	return &eventMonitor{studio: s, filter: yui.NewValue(""), pauseLabel: yui.NewValue("Pause"), severity: yui.NewValue(0),
		count: yui.NewValue(0), rows: yui.NewValue(0), selectedRow: yui.NewValue(-1)}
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
	e.rows.Set(len(e.display))
	e.selectedRow.Set(selection)
	if e.list != nil {
		e.list.InvalidateData()
		e.studio.app.Context().Invalidate()
	}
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
		s.monitor.Replace(e.panel())
		e.queueRefresh()
	} else {
		s.monitor.Replace(nil)
		e.list = nil
	}
}

func (e *eventMonitor) panel() widget.Widget {
	s := e.studio
	e.list = listview.New(listview.ItemCountSignal(e.rows), listview.FixedItemHeight(25),
		listview.PainterOpt(material3.ListViewPainter{Theme: s.widgetTheme}),
		listview.SelectionModeOpt(listview.SelectionSingle), listview.SelectedIndexSignal(e.selectedRow),
		listview.BuildItem(func(item listview.ItemContext) widget.Widget {
			if item.Index < 0 || item.Index >= len(e.display) {
				return primitives.Text("")
			}
			return primitives.Box(primitives.Text(e.display[item.Index].text()).FontFamily("Consolas").FontSize(12)).PaddingLeft(6)
		}),
		listview.OnSelectionChange(func(index int) {
			if index >= 0 && index < len(e.display) {
				e.selected = e.display[index].sequence
			}
		}))
	pause := s.action("Pause", func() {
		e.paused = !e.paused
		if e.paused {
			e.pauseLabel.Set("Resume")
		} else {
			e.pauseLabel.Set("Pause")
		}
		e.queueRefresh()
	}, button.TextSignal(e.pauseLabel))
	controls := primitives.HBox(label("Event monitor"),
		primitives.Box(s.field(textfield.ValueSignal(e.filter), textfield.Placeholder("Filter widget ID"),
			textfield.A11yLabel("Filter event widget ID"), textfield.OnChange(func(string) { e.queueRefresh() }))).Width(145),
		dropdown.New(dropdown.Items("All levels", "Info", "Warning", "Error"), dropdown.SelectedSignal(e.severity),
			dropdown.PainterOpt(material3.DropdownPainter{Theme: s.widgetTheme}),
			dropdown.A11yHint("Event severity"), dropdown.OnChange(func(int, string) { e.queueRefresh() })),
		pause, s.action("Clear", e.clear), s.action("Copy selected", func() {
			i := e.selectedRow.Get()
			if i >= 0 && i < len(e.display) {
				widget.ClipboardWrite(e.display[i].text())
				s.message.Set("Event copied.")
			} else {
				s.message.Set("Select an event to copy.")
			}
		}),
	).Gap(8).CrossAlign(primitives.CrossAxisCenter)
	return primitives.VBox(controls, primitives.Box(e.list).Height(104).CrossAlign(primitives.CrossAxisStretch)).
		Gap(5).PaddingXY(12, 8).Background(s.palette.Colors.Surface).CrossAlign(primitives.CrossAxisStretch)
}
