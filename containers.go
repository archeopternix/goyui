package yui

import (
	"math"
	"slices"

	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/geometry"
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
	Dashed             bool
	BorderWidth        float32
	BorderColor        Color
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
		if style.Surface == Transparent && !style.Border && !style.Dashed {
			return b
		}
		frame := newThemedBox(b, p, func(box *primitives.BoxWidget, tokens AppearanceSnapshot) {
			switch style.Surface {
			case Raised:
				box.Background(tokens.Surface)
			case AccentTint:
				box.Background(orColor(tokens.Colors.Tint, tokens.Accent.WithAlpha(.12)))
			}
			if style.Border && !style.Dashed {
				box.BorderStyle(max(1, style.BorderWidth), style.borderColor(tokens))
			}
		})
		if style.Dashed {
			return &dashedBox{frame, style}
		}
		return frame
	}}
}

func (s BoxStyle) borderColor(t AppearanceSnapshot) Color {
	if t.HighContrast {
		return t.Text
	}
	fallback := t.Divider
	if s.Surface == AccentTint {
		fallback = orColor(t.Colors.TintBorder, t.Accent)
	}
	return orColor(s.BorderColor, fallback)
}

type dashedBox struct {
	*themedBox
	style BoxStyle
}

func (b *dashedBox) Draw(ctx widget.Context, c widget.Canvas) {
	b.themedBox.Draw(ctx, c)
	width := max(1, b.style.BorderWidth)
	r := b.Bounds().Expand(-width / 2)
	radius := min(float32(b.style.Radius), r.Width()/2, r.Height()/2)
	ink := b.style.borderColor(b.appearance.Snapshot())
	for _, y := range []float32{r.Min.Y, r.Max.Y} {
		for x := r.Min.X + radius; x < r.Max.X-radius; x += 10 {
			c.DrawLine(geometry.Pt(x, y), geometry.Pt(min(x+6, r.Max.X-radius), y), ink, width)
		}
	}
	for _, x := range []float32{r.Min.X, r.Max.X} {
		for y := r.Min.Y + radius; y < r.Max.Y-radius; y += 10 {
			c.DrawLine(geometry.Pt(x, y), geometry.Pt(x, min(y+6, r.Max.Y-radius)), ink, width)
		}
	}
	if radius > 0 {
		for j, p := range []geometry.Point{geometry.Pt(r.Max.X-radius, r.Max.Y-radius), geometry.Pt(r.Min.X+radius, r.Max.Y-radius), geometry.Pt(r.Min.X+radius, r.Min.Y+radius), geometry.Pt(r.Max.X-radius, r.Min.Y+radius)} {
			c.StrokeArc(p, radius, float64(j)*math.Pi/2, math.Pi/2, ink, width)
		}
	}
}

// Outline frames a component with a theme-aware border and a small inset.
func Outline(content Component) Component {
	return composition{[]Component{content}, func(p painters, children []widget.Widget) widget.Widget {
		box := primitives.VBox(children...).Padding(2).Rounded(4).CrossAlign(primitives.CrossAxisStretch)
		return newThemedBox(box, p, func(box *primitives.BoxWidget, style AppearanceSnapshot) {
			border := style.Background.Lerp(style.Text, .32)
			if style.Profile == Windows11 {
				border = style.Outline
			}
			box.Rounded(style.ControlRadius).BorderStyle(1, border)
		})
	}}
}

type themedBox struct {
	*primitives.BoxWidget
	appearance AppearanceContext
	configure  func(*primitives.BoxWidget, AppearanceSnapshot)
}

func newThemedBox(box *primitives.BoxWidget, style painters, configure func(*primitives.BoxWidget, AppearanceSnapshot)) *themedBox {
	appearance := AppearanceContext{style}
	configure(box, appearance.Snapshot())
	return &themedBox{BoxWidget: box, appearance: appearance, configure: configure}
}

func (b *themedBox) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	b.configure(b.BoxWidget, b.appearance.Snapshot())
	return b.BoxWidget.Layout(ctx, limits)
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
	return composition{[]Component{child}, func(p painters, children []widget.Widget) widget.Widget {
		direction := scrollview.Vertical
		if horizontal {
			direction = scrollview.Both
		}
		return scrollview.New(children[0], scrollview.DirectionOpt(direction), scrollview.OnScroll(onScroll),
			scrollview.PainterOpt(controlPainter{p}))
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
