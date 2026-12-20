package yui

import (
	"time"

	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/layout"
	"github.com/gogpu/ui/widget"
)

// TooltipOptions overrides the static label with Text when supplied.
type TooltipOptions struct {
	Text  ReadonlyValue[string]
	Delay time.Duration
	Side  string // top, left, right or bottom (default)
}

func (o TooltipOptions) placement() popover.Placement {
	switch o.Side {
	case "top":
		return popover.Top
	case "left":
		return popover.Left
	case "right":
		return popover.Right
	}
	return popover.Bottom
}

// Tooltip adds hover help without changing the child's focus or enabled state.
func Tooltip(child Component, label string, o TooltipOptions) Component {
	return WrapNative(child, func(w widget.Widget) widget.Widget {
		// An explicit tooltip supersedes the icon button's automatic label.
		if a, ok := w.(*styledAction); ok {
			a.view.externalTip = true
		}
		return &tipPane{Pane: Arrange(nil, layout.Style{}, w), tip: hoverTip{text: label, options: o}}
	})
}

type tipPane struct {
	*Pane
	tip hoverTip
}

func (p *tipPane) Mount(ctx widget.Context) {
	p.Pane.Mount(ctx)
	if v := p.tip.options.Text; v != nil && ctx.Scheduler() != nil {
		p.AddBinding(Observe(v).bind(p, ctx.Scheduler()))
	}
}
func (p *tipPane) Unmount() { p.tip.close(); p.Pane.Unmount() }
func (p *tipPane) Event(ctx widget.Context, e event.Event) bool {
	if m, ok := e.(*event.MouseEvent); ok {
		if m.MouseType == event.MouseMove && m.Buttons == 0 && p.tip.popup == nil {
			enter := *m
			enter.MouseType = event.MouseEnter
			p.tip.event(ctx, &enter, p.ScreenBounds())
		} else {
			p.tip.event(ctx, e, p.ScreenBounds())
		}
	}
	return p.Pane.Event(ctx, e)
}
