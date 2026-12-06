package yui

import (
	"context"
	"time"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// Collapsible creates a section with a bound expanded state.
func Collapsible(title string, expanded Value[bool], content Component, onToggle func(bool)) Component {
	return composition{[]Component{content}, func(p painters, children []widget.Widget) widget.Widget {
		return collapsible.New(collapsible.Title(title), collapsible.ExpandedSignal(expanded), collapsible.Content(children[0]),
			collapsible.OnToggle(onToggle), collapsible.PainterOpt(material3.CollapsiblePainter{Theme: p.material}))
	}}
}

// Popover anchors dismissible content to a trigger component.
func Popover(label string, content Component, onShow, onHide func()) Component {
	return composition{[]Component{content}, func(p painters, children []widget.Widget) widget.Widget {
		view := &anchoredPopover{}
		view.Widget = button.New(button.TextOpt(label), button.VariantOpt(button.Outlined), button.SizeOpt(button.Small),
			button.PainterOpt(p.button), button.OnClick(func() {
				if view.ctx != nil {
					view.overlay.Toggle(view.ctx)
				}
			}))
		view.overlay = popover.NewPopover(popover.TriggerWidget(view.Widget), popover.Content(children[0]), popover.ContentSize(270, 100),
			popover.OnShow(onShow), popover.OnHide(onHide), popover.PainterOpt(material3.PopoverPainter{Theme: p.material}))
		return view
	}}
}

type anchoredPopover struct {
	*button.Widget
	overlay *popover.Popover
	ctx     widget.Context
}

func (p *anchoredPopover) Mount(ctx widget.Context) {
	p.ctx = ctx
	p.Widget.Mount(ctx)
}

func (p *anchoredPopover) Unmount() {
	if p.ctx != nil {
		p.overlay.Hide(p.ctx)
		p.ctx = nil
	}
	p.overlay.Unmount()
	p.Widget.Unmount()
}

// DialogAction describes a button in a GoYUI dialog.
type DialogAction struct {
	Label   string
	Default bool
	Action  func()
}

// ShowDialog displays a dialog with custom content and actions on the UI thread.
func (a *App) ShowDialog(title string, content Component, onClose func(), actions ...DialogAction) error {
	style := a.contentStyle
	if style.material == nil {
		var err error
		_, style, err = a.design.resolve()
		if err != nil {
			return err
		}
	}
	body, err := buildContent(content, style)
	if err != nil {
		return err
	}
	choices := make([]dialog.Action, len(actions))
	for i, action := range actions {
		choices[i] = dialog.Action{Label: action.Label, Default: action.Default, OnClick: action.Action}
	}
	dialog.New(dialog.Title(title), dialog.Content(body), dialog.Actions(choices...), dialog.OnClose(onClose),
		dialog.EscapeToCloseOpt(true), dialog.PainterOpt(material3.DialogPainter{Theme: style.material})).Show(a.Context())
	return nil
}

// Notification displays a message with optional acknowledge and dismiss actions.
func Notification(title, message string, acknowledge, dismiss func()) Component {
	var actions []Component
	if acknowledge != nil {
		actions = append(actions, Button("Acknowledge").Small().Secondary().OnClick(acknowledge))
	}
	if dismiss != nil {
		actions = append(actions, Button("Dismiss").Small().Secondary().OnClick(dismiss))
	}
	return Panel().Gap(8).Children(Text(title).Bold(), Text(message), Row().Gap(8).Children(actions...))
}

// Toast displays a short message with a manual dismiss action.
func Toast(message string, dismiss func()) Component {
	return Panel().Children(Row().Gap(8).Align(Center).Children(Text(message), Button("Dismiss").Small().Secondary().OnClick(dismiss)))
}

// Confirm asks a question and reports the result once, including dismissal.
func (a *App) Confirm(title, message string, result func(bool)) error {
	responded := false
	resolve := func(yes bool) {
		if responded {
			return
		}
		responded = true
		if result != nil {
			result(yes)
		}
	}
	return a.ShowDialog(title, Text(message), func() { resolve(false) }, DialogAction{Label: "Cancel", Action: func() { resolve(false) }},
		DialogAction{Label: "Confirm", Default: true, Action: func() { resolve(true) }})
}

// LineChart displays the most recent points from a bound series.
func LineChart(label string, points state.ReadonlySignal[[]float64], limit int) Component {
	return nativeFactory(func(p painters) widget.Widget {
		series := mappedSignal[[]float64, []linechart.Series]{points, func(values []float64) []linechart.Series {
			if limit > 0 && len(values) > limit {
				values = values[len(values)-limit:]
			}
			samples := make([]linechart.DataPoint, len(values))
			for i, value := range values {
				samples[i] = linechart.DataPoint{Value: value}
			}
			return []linechart.Series{{Label: label, Color: p.palette.Colors.Primary, Points: samples}}
		}}
		return linechart.New(linechart.MaxPoints(limit), linechart.YRange(0, 100), linechart.ShowGrid(true), linechart.ShowLabels(true),
			linechart.BackgroundColor(p.palette.Colors.Surface), linechart.GridColor(p.palette.Colors.Outline),
			linechart.SeriesReadonlySignal(series), linechart.PainterOpt(material3.LineChartPainter{Theme: p.material}))
	})
}

// SearchBox coalesces text edits on the UI thread and submits immediately on Enter.
func (a *App) SearchBox(ctx context.Context, label string, value Value[string], delay time.Duration, search func(string)) *TextFieldBuilder {
	var timer *time.Timer
	var generation uint64
	invalidate := func() {
		generation++
		if timer != nil {
			timer.Stop()
		}
	}
	return TextField(label).Bind(value).OnChange(func(text string) {
		invalidate()
		current := generation
		timer = time.AfterFunc(delay, func() {
			_ = a.Post(ctx, func() {
				if current == generation && value.Get() == text && search != nil {
					search(text)
				}
			})
		})
	}).OnSubmit(func(text string) {
		invalidate()
		if search != nil && ctx.Err() == nil {
			search(text)
		}
	})
}
