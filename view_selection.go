package yui

import (
	"sync/atomic"

	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/gridview"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// SelectionAction describes a user's request for the active row or cell.
type SelectionAction uint8

const (
	// SelectOnly replaces the selection.
	SelectOnly SelectionAction = iota
	// SelectToggle toggles the active item.
	SelectToggle
	// SelectRange extends selection from the anchor to the active item.
	SelectRange
)

// ViewSelection provides selection highlighting and modifier-aware input.
// The focus cursor is bound separately so keyboard navigation can move it
// without discarding the selection.
type ViewSelection[T comparable] struct {
	Contains func(T) bool
	Choose   func(T, SelectionAction)
}

type selectionInput[T comparable] struct {
	Value[T]
	options      ViewSelection[T]
	empty        T
	probing, hit atomic.Bool
}

func (s *selectionInput[T]) Get() T {
	// Native selection setters skip repeated clicks on the cursor item.
	if s.probing.Load() && !s.hit.Load() {
		return s.empty
	}
	return s.Value.Get()
}

func (s *selectionInput[T]) Set(value T) {
	s.hit.Store(true)
	s.Value.Set(value)
}

func (s *selectionInput[T]) handle(ctx widget.Context, e event.Event, view widget.Widget, native widget.Widget, dirty func()) bool {
	var modifiers event.Modifiers
	switch eventValue := e.(type) {
	case *event.MouseEvent:
		if eventValue.MouseType != event.MousePress || eventValue.Button != event.ButtonLeft {
			return native.Event(ctx, e)
		}
		s.hit.Store(false)
		s.probing.Store(true)
		consumed := native.Event(selectionFocus{Context: ctx, native: native, view: view}, e)
		s.probing.Store(false)
		if !s.hit.Load() {
			return consumed
		}
		modifiers = eventValue.Modifiers()
	case *event.KeyEvent:
		if eventValue.Key != event.KeySpace || eventValue.KeyType != event.KeyPress || !ctx.IsFocused(view) {
			return native.Event(ctx, e)
		}
		modifiers = eventValue.Modifiers()
	default:
		return native.Event(ctx, e)
	}
	if current := s.Value.Get(); current != s.empty && s.options.Choose != nil {
		action := SelectOnly
		if modifiers.IsShift() {
			action = SelectRange
		} else if modifiers.IsCtrl() {
			action = SelectToggle
		}
		s.options.Choose(current, action)
		dirty()
		ctx.Invalidate()
	}
	return true
}

type selectionFocus struct {
	widget.Context
	native, view widget.Widget
}

func (c selectionFocus) RequestFocus(target widget.Widget) {
	if target == c.native {
		target = c.view
	}
	c.Context.RequestFocus(target)
}

func (c selectionFocus) CapturePointer(target widget.Widget) {
	if capture, ok := c.Context.(widget.PointerCapturer); ok {
		capture.CapturePointer(target)
	}
}

func (c selectionFocus) ReleasePointer(target widget.Widget) {
	if capture, ok := c.Context.(widget.PointerCapturer); ok {
		capture.ReleasePointer(target)
	}
}

type listSelectionPainter struct {
	listview.Painter
	contains   func(int) bool
	appearance AppearanceContext
}

func (p listSelectionPainter) PaintItemBackground(canvas widget.Canvas, item listview.ItemPaintState) {
	item.Selected = p.contains(item.Index)
	p.Painter.PaintItemBackground(canvas, item)
	if item.Selected {
		p.Painter.PaintSelection(canvas, item)
	} else {
		drawSelectionCursor(canvas, item.Bounds, item.Focused, p.appearance.Snapshot().FocusRing)
	}
}

func (listSelectionPainter) PaintSelection(widget.Canvas, listview.ItemPaintState) {}

type gridSelectionPainter struct {
	gridview.Painter
	contains   func(int) bool
	appearance AppearanceContext
}

func (p gridSelectionPainter) PaintCellBackground(canvas widget.Canvas, item gridview.CellPaintState) {
	item.Selected = p.contains(item.Index)
	p.Painter.PaintCellBackground(canvas, item)
	if item.Selected {
		p.Painter.PaintSelection(canvas, item)
	} else {
		drawSelectionCursor(canvas, item.Bounds, item.Focused, p.appearance.Snapshot().FocusRing)
	}
}

func (gridSelectionPainter) PaintSelection(widget.Canvas, gridview.CellPaintState) {}

type treeSelectionPainter struct {
	treeview.Painter
	contains   func(string) bool
	appearance AppearanceContext
}

func (p treeSelectionPainter) PaintRowBackground(canvas widget.Canvas, item treeview.RowPaintState) {
	item.Selected = p.contains(item.Node.ID)
	p.Painter.PaintRowBackground(canvas, item)
	if item.Selected {
		p.Painter.PaintSelection(canvas, item)
	} else {
		drawSelectionCursor(canvas, item.Bounds, item.Focused, p.appearance.Snapshot().FocusRing)
	}
}

func (treeSelectionPainter) PaintSelection(widget.Canvas, treeview.RowPaintState) {}

type tableSelectionPainter struct {
	datatable.Painter
	contains func(int) bool
}

func (p tableSelectionPainter) PaintRow(canvas widget.Canvas, item datatable.RowPaintState) {
	item.Selected = p.contains(item.RowIndex)
	p.Painter.PaintRow(canvas, item)
}

func drawSelectionCursor(canvas widget.Canvas, bounds geometry.Rect, focused bool, ink widget.Color) {
	if focused && bounds.Width() > 2 && bounds.Height() > 2 {
		bounds.Min = bounds.Min.Add(geometry.Pt(1, 1))
		bounds.Max = bounds.Max.Sub(geometry.Pt(1, 1))
		canvas.StrokeRect(bounds, ink, 1)
	}
}
