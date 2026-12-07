package yui

import (
	"context"
	"slices"
	"time"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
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

// DialogOptions controls how a modal dialog can be dismissed.
type DialogOptions struct {
	KeepOpenOnBackdrop bool
	DisableEscape      bool
}

func (o DialogOptions) native() []dialog.Option {
	return []dialog.Option{dialog.DismissibleOpt(!o.KeepOpenOnBackdrop), dialog.EscapeToCloseOpt(!o.DisableEscape)}
}

// ShowDialog displays a dialog with custom content and actions on the UI thread.
func (a *App) ShowDialog(title string, content Component, onClose func(), actions ...DialogAction) error {
	return a.ShowDialogWithOptions(title, content, DialogOptions{}, onClose, actions...)
}

// ShowDialogWithOptions displays a modal dialog with configurable dismissal.
func (a *App) ShowDialogWithOptions(title string, content Component, options DialogOptions, onClose func(), actions ...DialogAction) error {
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
	native := append(options.native(), dialog.Title(title), dialog.Content(body), dialog.Actions(choices...), dialog.OnClose(onClose),
		dialog.PainterOpt(material3.DialogPainter{Theme: style.material}))
	dialog.New(native...).Show(a.Context())
	return nil
}

// NotificationSeverity controls the accent of a notification.
type NotificationSeverity uint8

const (
	// NotificationInfo uses a blue accent.
	NotificationInfo NotificationSeverity = iota + 1
	// NotificationWarning uses a yellow accent.
	NotificationWarning
	// NotificationError uses a red accent.
	NotificationError
)

// Notification displays a message with optional acknowledge and dismiss actions.
func Notification(title, message string, acknowledge, dismiss func()) Component {
	return NotificationWithSeverity(0, title, message, acknowledge, dismiss)
}

// NotificationWithSeverity displays a message with a severity accent.
func NotificationWithSeverity(severity NotificationSeverity, title, message string, acknowledge, dismiss func()) Component {
	var actions []Component
	if acknowledge != nil {
		actions = append(actions, Button("Acknowledge").Small().Secondary().OnClick(acknowledge))
	}
	if dismiss != nil {
		actions = append(actions, Button("Dismiss").Small().Secondary().OnClick(dismiss))
	}
	content := []Component{Text(title).Bold(), Text(message), Row().Gap(8).Children(actions...)}
	var accent widget.Color
	switch severity {
	case NotificationInfo:
		accent = widget.Hex(0x3988E8)
	case NotificationWarning:
		accent = widget.Hex(0xD5A400)
	case NotificationError:
		accent = widget.Hex(0xE15353)
	default:
		return Panel().Gap(8).Children(content...)
	}
	return composition{content, func(_ painters, children []widget.Widget) widget.Widget {
		return primitives.VBox(children...).Gap(8).Padding(12).Rounded(6).
			Background(accent.WithAlpha(.16)).BorderStyle(1, accent)
	}}
}

// Toast displays a short message with a manual dismiss action.
func Toast(message string, dismiss func()) Component {
	return Panel().Children(Row().Gap(8).Align(Center).Children(Text(message), Button("Dismiss").Small().Secondary().OnClick(dismiss)))
}

// Confirm asks a question and reports the result once, including dismissal.
func (a *App) Confirm(title, message string, result func(bool)) error {
	return a.ConfirmWithOptions(title, message, DialogOptions{}, result)
}

// ConfirmWithOptions reports the result once, using the given dismissal rules.
func (a *App) ConfirmWithOptions(title, message string, options DialogOptions, result func(bool)) error {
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
	return a.ShowDialogWithOptions(title, Text(message), options, func() { resolve(false) }, DialogAction{Label: "Cancel", Action: func() { resolve(false) }},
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
			linechart.SeriesReadonlySignal(series), linechart.PainterOpt(insetChartPainter{material3.LineChartPainter{Theme: p.material}}))
	})
}

type insetChartPainter struct{ material3.LineChartPainter }

func (p insetChartPainter) PaintChart(canvas widget.Canvas, chart linechart.PaintState) {
	const labelInset = 10
	plot := chart.PlotArea
	if chart.ShowLabels && plot.Height() > 2*labelInset {
		chart.PlotArea.Min.Y += labelInset
		chart.PlotArea.Max.Y -= labelInset
		scaleY := chart.PlotArea.Height() / plot.Height()
		mapY := func(y float32) float32 { return chart.PlotArea.Min.Y + (y-plot.Min.Y)*scaleY }
		chart.GridLines = slices.Clone(chart.GridLines)
		for i := range chart.GridLines {
			chart.GridLines[i].Y = mapY(chart.GridLines[i].Y)
		}
		chart.SeriesLines = slices.Clone(chart.SeriesLines)
		for i, source := range chart.SeriesLines {
			points := slices.Clone(source)
			for j := range points {
				points[j] = geometry.Pt(points[j].X, mapY(points[j].Y))
			}
			chart.SeriesLines[i] = points
		}
	}
	p.LineChartPainter.PaintChart(canvas, chart)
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
