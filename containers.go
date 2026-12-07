package yui

import (
	"slices"

	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/layout"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// Alignment sets cross-axis placement for layout children.
type Alignment uint8

const (
	// Start aligns children at the leading edge.
	Start Alignment = iota
	// Center centers children.
	Center
	// End aligns children at the trailing edge.
	End
	// Stretch fills the layout's cross axis.
	Stretch
)

func (a Alignment) boxAlignment() primitives.CrossAxisAlignment {
	switch a {
	case Center:
		return primitives.CrossAxisCenter
	case End:
		return primitives.CrossAxisEnd
	case Stretch:
		return primitives.CrossAxisStretch
	default:
		return primitives.CrossAxisStart
	}
}

// Surface selects the background of a Box.
type Surface uint8

const (
	// Transparent leaves the background unpainted.
	Transparent Surface = iota
	// Raised uses the theme's surface color.
	Raised
	// AccentTint uses a subtle tint of the theme's primary color.
	AccentTint
)

// BoxStyle sets spacing, size, and surface styling for a Box.
type BoxStyle struct {
	Width, Height      int
	PaddingX, PaddingY int
	Gap, Radius        int
	Horizontal         bool
	Align              Alignment
	Surface            Surface
	Border             bool
}

// Box groups components in a themed surface with optional sizing and padding.
func Box(style BoxStyle, children ...Component) Component {
	return composition{slices.Clone(children), func(p painters, children []widget.Widget) widget.Widget {
		b := primitives.VBox(children...)
		if style.Horizontal {
			b = primitives.HBox(children...)
		}
		b.PaddingXY(float32(style.PaddingX), float32(style.PaddingY)).Gap(float32(style.Gap)).
			Rounded(float32(style.Radius)).CrossAlign(style.Align.boxAlignment())
		if style.Width > 0 {
			b.Width(float32(style.Width))
		}
		if style.Height > 0 {
			b.Height(float32(style.Height))
		}
		switch style.Surface {
		case Raised:
			b.Background(p.palette.Colors.Surface)
		case AccentTint:
			b.Background(p.palette.Colors.Primary.WithAlpha(0.12))
		}
		if style.Border {
			b.BorderStyle(1, p.palette.Colors.Divider)
		}
		return b
	}}
}

// Outline frames a component with a theme-aware border and a small inset.
func Outline(content Component) Component {
	return composition{[]Component{content}, func(p painters, children []widget.Widget) widget.Widget {
		colors := p.palette.Colors
		return primitives.VBox(children...).Padding(2).Rounded(4).CrossAlign(primitives.CrossAxisStretch).
			BorderStyle(1, colors.Background.Lerp(colors.OnSurface, .32))
	}}
}

// Expanded lets a child fill space left by its siblings.
func Expanded(child Component) Component {
	return composition{[]Component{child}, func(_ painters, children []widget.Widget) widget.Widget {
		return primitives.Expanded(children[0])
	}}
}

// FlexItem pairs a component with its relative grow factor.
type FlexItem struct {
	Content Component
	Grow    float32
}

// Flex lays out flexible items across one or more rows.
func Flex(gap int, wrap bool, align Alignment, items ...FlexItem) Component {
	children := make([]Component, len(items))
	styles := make([]layout.Style, len(items))
	for i, item := range items {
		children[i] = item.Content
		styles[i] = layout.DefaultStyle().WithFlex(item.Grow, 1, layout.Auto())
	}
	style := layout.DefaultStyle()
	style.Gap = float32(gap)
	if wrap {
		style.FlexWrap = layout.FlexWrapOn
	}
	switch align {
	case Center:
		style.AlignItems = layout.AlignItemsCenter
	case End:
		style.AlignItems = layout.AlignItemsEnd
	case Stretch:
		style.AlignItems = layout.AlignItemsStretch
	default:
		style.AlignItems = layout.AlignItemsStart
	}
	return composition{children, func(_ painters, children []widget.Widget) widget.Widget {
		return Arrange(&layout.FlexLayout{}, style, children...).ChildStyles(styles...)
	}}
}

// Stack overlays children in draw order with the given alignment.
func Stack(align Alignment, children ...Component) Component {
	return composition{slices.Clone(children), func(_ painters, children []widget.Widget) widget.Widget {
		stack := layout.StackLayout{Direction: layout.StackZ}
		switch align {
		case Center:
			stack.Alignment = layout.StackAlignCenter
		case End:
			stack.Alignment = layout.StackAlignEnd
		default:
			stack.Alignment = layout.StackAlignStart
		}
		return Arrange(&stack, layout.DefaultStyle(), children...)
	}}
}

// ScrollContent provides a scrollable viewport for an existing component.
func ScrollContent(child Component, horizontal bool, onScroll func(x, y float32)) Component {
	return composition{[]Component{child}, func(_ painters, children []widget.Widget) widget.Widget {
		direction := scrollview.Vertical
		if horizontal {
			direction = scrollview.Both
		}
		return scrollview.New(children[0], scrollview.DirectionOpt(direction), scrollview.OnScroll(onScroll))
	}}
}

// Region is a single UI location whose component can be replaced independently.
type Region struct {
	child   Component
	pane    *Pane
	style   painters
	visible bool
}

// NewRegion creates a visible region, optionally with initial content.
func NewRegion(child Component) *Region { return &Region{child: child, visible: true} }

// Build captures the region as a component. Use each region once in a widget tree.
func (r *Region) Build() (Node, error) {
	var children []Component
	if r.child != nil {
		children = append(children, r.child)
	}
	return (composition{children, func(p painters, children []widget.Widget) widget.Widget {
		var initial widget.Widget
		if len(children) > 0 {
			initial = children[0]
		}
		r.pane, r.style = Slot(initial), p
		r.pane.SetVisible(r.visible)
		return r.pane
	}}).Build()
}

// Replace builds new content before swapping it in on the UI thread.
func (r *Region) Replace(child Component) error {
	if r.pane != nil {
		var root widget.Widget
		if child != nil {
			var err error
			root, err = buildContent(child, r.style)
			if err != nil {
				return err
			}
		}
		r.pane.Replace(root)
	} else if child != nil {
		if _, err := child.Build(); err != nil {
			return err
		}
	}
	r.child = child
	return nil
}

// SetVisible controls the region's visibility on the UI thread.
func (r *Region) SetVisible(visible bool) {
	r.visible = visible
	if r.pane != nil {
		r.pane.SetVisible(visible)
		if r.pane.ctx != nil {
			r.pane.ctx.Invalidate()
		}
	}
}
