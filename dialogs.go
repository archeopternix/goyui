package yui

import (
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// Alert displays an informational native dialog on the UI thread.
func (a *App) Alert(title, message string) {
	a.AlertWithOptions(title, message, DialogOptions{})
}

// AlertWithOptions displays a message with configurable dismissal.
func (a *App) AlertWithOptions(title, message string, dismissal DialogOptions) {
	style, err := a.resolvedStyle()
	if err != nil {
		_, style, _ = Fluent.resolve()
	}
	options := append(dismissal.native(), dialog.Title(title), dialog.MaxWidth(420),
		dialog.Actions(dialog.Action{Label: "Close", Default: true}),
		dialog.PainterOpt(controlPainter{style}))
	if message != "" {
		options = append(options, dialog.Content(primitives.Text(message)))
	}
	dialog.New(options...).Show(a.Context())
}

// DialogAction describes a button in a GoYUI dialog.
type DialogAction struct {
	Label   string
	Default bool
	Action  func()
}

// DialogOptions configures modal dismissal and read-only content scrolling.
type DialogOptions struct {
	KeepOpenOnBackdrop bool
	DisableEscape      bool
	Scrollable         bool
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
	style, err := a.resolvedStyle()
	if err != nil {
		return err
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
		dialog.PainterOpt(controlPainter{style}))
	ctx := a.Context()
	if options.Scrollable && ctx.OverlayManager() != nil {
		ctx = &scrollDialogContext{Context: ctx, body: body}
	}
	dialog.New(native...).Show(ctx)
	return nil
}

// GoGPU/UI v0.1.58 paints dialog content but dispatches events only to
// dialog actions. Keep its surface and dismissal logic for scrollable reviews.
type scrollDialogContext struct {
	widget.Context
	body    widget.Widget
	overlay *scrollDialog
}

func (d *scrollDialogContext) OverlayManager() widget.OverlayManager { return d }
func (d *scrollDialogContext) PushOverlay(surface widget.Widget, dismiss func()) {
	d.overlay = &scrollDialog{Widget: surface, ctx: d}
	d.Context.OverlayManager().PushOverlay(d.overlay, dismiss)
}
func (d *scrollDialogContext) PopOverlay() { d.Context.OverlayManager().PopOverlay() }
func (d *scrollDialogContext) RemoveOverlay(w widget.Widget) {
	if w == d.overlay.Widget {
		w = d.overlay
	}
	d.Context.OverlayManager().RemoveOverlay(w)
}

type scrollDialog struct {
	widget.Widget
	ctx *scrollDialogContext
	tip *labelTip
}

func (d *scrollDialog) Children() []widget.Widget { return []widget.Widget{d.ctx.body} }
func (d *scrollDialog) Draw(ctx widget.Context, c widget.Canvas) {
	d.Widget.Draw(ctx, c)
	if d.tip != nil {
		d.tip.Draw(ctx, c)
	}
}

// Modal surfaces consume mouse motion before the normal hover dispatcher.
// Paint the tooltip in the dialog so it cannot intercept modal shortcuts.
func reviewTip(w widget.Widget, pos geometry.Point) *labelTip {
	if label, ok := w.(*observedText); ok && label.tip.text != "" && label.ScreenBounds().Contains(pos) {
		return &labelTip{TextWidget: primitives.Text(label.tip.text), anchor: label.ScreenBounds()}
	}
	for _, child := range w.Children() {
		if tip := reviewTip(child, pos); tip != nil {
			return tip
		}
	}
	return nil
}

func (d *scrollDialog) Event(ctx widget.Context, e event.Event) bool {
	body := d.ctx.body
	previous := d.tip
	d.tip = nil
	if m, ok := e.(*event.MouseEvent); ok && m.MouseType == event.MouseMove {
		d.tip = reviewTip(body, m.Position)
	}
	if previous != nil || d.tip != nil {
		ctx.Invalidate()
	}
	switch ev := e.(type) {
	case *event.MouseEvent, *event.WheelEvent:
		if body.Event(ctx, e) {
			return true
		}
	case *event.KeyEvent:
		switch ev.Key {
		case event.KeyUp, event.KeyDown, event.KeyPageUp, event.KeyPageDown, event.KeyHome, event.KeyEnd:
			if scrollReview(ctx, body, ev) {
				return true
			}
		}
	}
	return d.Widget.Event(d.ctx, e)
}

// A modal owns keyboard focus. Only its scrollable child handles navigation keys.
func scrollReview(ctx widget.Context, w widget.Widget, e *event.KeyEvent) bool {
	switch view := w.(type) {
	case *listview.Widget:
		view.SetFocused(true)
		return view.Event(ctx, e)
	case *scrollview.Widget:
		view.SetFocused(true)
		return view.Event(ctx, e)
	}
	for _, child := range w.Children() {
		if scrollReview(ctx, child, e) {
			return true
		}
	}
	return false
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
