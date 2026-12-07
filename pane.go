package yui

import (
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/layout"
	"github.com/gogpu/ui/widget"
)

// Pane adapts a native layout algorithm to a tree of widgets.
type Pane struct {
	widget.WidgetBase
	children []widget.Widget
	algo     layout.LayoutAlgorithm
	style    layout.Style
	styles   []layout.Style
	ctx      widget.Context
	watch    func() widget.Unbinder
}

// Arrange creates a pane using a GoGPU/UI layout algorithm.
func Arrange(algorithm layout.LayoutAlgorithm, style layout.Style, children ...widget.Widget) *Pane {
	p := &Pane{children: children, algo: algorithm, style: style}
	p.SetVisible(true)
	p.SetEnabled(true)
	return p
}

// ChildStyles sets per-child layout styles before mounting.
func (p *Pane) ChildStyles(styles ...layout.Style) *Pane {
	p.styles = styles
	return p
}

// Slot is a pane whose single child can be replaced independently.
func Slot(child widget.Widget) *Pane {
	p := &Pane{}
	p.SetVisible(true)
	p.SetEnabled(true)
	if child != nil {
		p.children = []widget.Widget{child}
	}
	return p
}

// Replace swaps a slot's content on the UI thread.
func (p *Pane) Replace(child widget.Widget) {
	for _, current := range p.children {
		if p.ctx != nil {
			for focused := p.ctx.FocusedWidget(); focused != nil; {
				if focused == current {
					p.ctx.ReleaseFocus(p.ctx.FocusedWidget())
					break
				}
				parent, ok := focused.(interface{ Parent() widget.Widget })
				if !ok {
					break
				}
				focused = parent.Parent()
			}
			widget.UnmountTree(current)
		}
	}
	p.children = nil
	if child != nil {
		p.children = []widget.Widget{child}
		if p.ctx != nil {
			if setter, ok := child.(interface{ SetParent(widget.Widget) }); ok {
				setter.SetParent(p)
			}
			widget.MountTree(child, p.ctx)
		}
	}
	p.MarkNeedsLayout()
	if p.ctx != nil {
		p.ctx.Invalidate()
	}
}

// Mount captures the UI context for scoped subtree replacements.
func (p *Pane) Mount(ctx widget.Context) {
	p.ctx = ctx
	if p.watch != nil {
		if stop := p.watch(); stop != nil {
			p.AddBinding(stop)
		}
	}
}

// Unmount releases the UI context.
func (p *Pane) Unmount() { p.ctx = nil }

// Children returns the contained widgets.
func (p *Pane) Children() []widget.Widget { return p.children }

// Layout measures and positions the contained widgets.
func (p *Pane) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := geometry.Size{}
	if p.algo != nil {
		size = p.arrange(ctx, c)
	} else if len(p.children) > 0 {
		child := p.children[0]
		size = widget.LayoutChild(child, ctx, c)
		place(child, geometry.Point{}, size)
	}
	size = c.Constrain(size)
	p.SetBounds(geometry.FromPointSize(p.Bounds().Min, size))
	return size
}

func (p *Pane) arrange(ctx widget.Context, c geometry.Constraints) geometry.Size {
	available := geometry.Sz(c.MaxWidth, c.MaxHeight)
	if _, flex := p.algo.(*layout.FlexLayout); !flex || p.style.FlexWrap != layout.FlexWrapOn || !c.HasBoundedWidth() {
		return p.layoutRow(ctx, p.children, 0, available, 0)
	}
	// The pinned FlexLayout lays out one line. Measure line breaks here
	// and delegate the positioning and flex sizing of each line to it.
	var width, height, lineWidth float32
	start := 0
	for i, child := range p.children {
		w := widget.LayoutChild(child, ctx, c.Loosen()).Width
		if i > start && lineWidth+p.style.Gap+w > available.Width {
			line := p.layoutRow(ctx, p.children[start:i], start, available, height)
			width = max(width, line.Width)
			height += line.Height + p.style.Gap
			start, lineWidth = i, 0
		}
		if i > start {
			lineWidth += p.style.Gap
		}
		lineWidth += w
	}
	last := p.layoutRow(ctx, p.children[start:], start, available, height)
	return geometry.Sz(max(width, last.Width), height+last.Height)
}

func (p *Pane) layoutRow(ctx widget.Context, children []widget.Widget, start int, available geometry.Size, y float32) geometry.Size {
	tree := &paneTree{LayoutTreeAdapter: layout.NewLayoutTreeAdapter(), widgets: children, ctx: ctx}
	tree.SetStyle(1, &p.style)
	for i := range children {
		if start+i < len(p.styles) {
			tree.SetStyle(layout.NodeID(i+2), &p.styles[start+i])
		}
	}
	size := p.algo.Compute(tree, 1, available).Size
	for i, child := range children {
		result := tree.GetLayout(layout.NodeID(i + 2))
		result.Position.Y += y
		widget.LayoutChild(child, ctx, geometry.Tight(result.Size))
		place(child, result.Position, result.Size)
	}
	return size
}

func place(child widget.Widget, at geometry.Point, size geometry.Size) {
	if bounded, ok := child.(interface{ SetBounds(geometry.Rect) }); ok {
		bounded.SetBounds(geometry.FromPointSize(at, size))
	}
}

// Draw paints children in layout order.
func (p *Pane) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !p.IsVisible() {
		return
	}
	canvas.PushTransform(p.Bounds().Min)
	for _, child := range p.children {
		widget.StampScreenOrigin(child, canvas)
		widget.DrawChild(child, ctx, canvas)
	}
	canvas.PopTransform()
}

// Event routes pointer events to children from front to back.
func (p *Pane) Event(ctx widget.Context, e event.Event) bool {
	if !p.IsVisible() || !p.IsEnabled() {
		return false
	}
	var pos geometry.Point
	hasPosition := true
	switch src := e.(type) {
	case *event.MouseEvent:
		local := *src
		local.Position = local.Position.Sub(p.Bounds().Min)
		pos, e = local.Position, &local
	case *event.WheelEvent:
		local := *src
		local.Position = local.Position.Sub(p.Bounds().Min)
		pos, e = local.Position, &local
	default:
		hasPosition = false
	}
	for i := len(p.children) - 1; i >= 0; i-- {
		child := p.children[i]
		if bounded, ok := child.(interface{ Bounds() geometry.Rect }); ok && hasPosition && !bounded.Bounds().Contains(pos) {
			continue
		}
		if child.Event(ctx, e) {
			return true
		}
	}
	return false
}

type paneTree struct {
	*layout.LayoutTreeAdapter
	widgets []widget.Widget
	ctx     widget.Context
}

func (t *paneTree) ChildCount(parent layout.NodeID) int {
	if parent == 1 {
		return len(t.widgets)
	}
	return 0
}

func (t *paneTree) ChildAt(parent layout.NodeID, i int) layout.NodeID {
	if i < 0 || i >= t.ChildCount(parent) {
		return layout.InvalidNodeID
	}
	return layout.NodeID(i + 2)
}

func (t *paneTree) Measure(id layout.NodeID, c geometry.Constraints) geometry.Size {
	return widget.LayoutChild(t.widgets[int(id)-2], t.ctx, c)
}
