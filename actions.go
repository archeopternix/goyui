package yui

import (
	"image"
	"image/color"
	"sort"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
	"golang.org/x/image/draw"
)

// ButtonStyle controls image placement and label geometry. IconOnly retains
// the button label for accessibility and the tooltip.
type ButtonStyle struct {
	Height, MinWidth, IconSize, Gap, LabelSize, BaselineInset float32
	Above, IconOnly, FullColor, Bold                          bool
}

// Icon displays a decorative or labeled image. Masks follow the accent color.
func Icon(src image.Image, alt string, size int, fullColor bool) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return &iconView{ImageWidget: primitives.Image(nil).Alt(alt), image: iconImage{src: src}, size: float32(size), full: fullColor, p: p}
	})
}

type iconView struct {
	*primitives.ImageWidget
	image iconImage
	size  float32
	full  bool
	p     painters
}

func (v *iconView) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := c.Constrain(geometry.Sz(v.size, v.size))
	v.SetBounds(geometry.FromPointSize(v.Bounds().Min, size))
	v.image.scale = ctx.Scale()
	return size
}

func (v *iconView) Draw(_ widget.Context, c widget.Canvas) {
	r := v.Bounds()
	v.image.draw(c, r.Center(), min(v.size, r.Width(), r.Height()), v.p.current().tokens.Accent, v.full)
}

// Keep only the last raster per mounted image, including its tint and device scale.
type iconImage struct {
	src              image.Image
	raster           *image.RGBA
	ink              Color
	scale, lastScale float32
}

func (i *iconImage) draw(c widget.Canvas, center geometry.Point, size float32, ink Color, full bool) {
	n := int(size)
	if i.src == nil || n < 1 || i.src.Bounds().Empty() {
		return
	}
	if full {
		ink = Color{}
	}
	if i.raster == nil || i.raster.Bounds().Dx() != n || i.ink != ink || i.lastScale != i.scale {
		dst := image.NewRGBA(image.Rect(0, 0, n, n))
		src := i.src.Bounds()
		w, h := n*src.Dx()/max(src.Dx(), src.Dy()), n*src.Dy()/max(src.Dx(), src.Dy())
		x, y := (n-w)/2, (n-h)/2
		draw.CatmullRom.Scale(dst, image.Rect(x, y, x+w, y+h), i.src, src, draw.Src, nil)
		if !full {
			r, g, b, a := ink.RGBA8()
			draw.DrawMask(dst, dst.Bounds(), image.NewUniform(color.NRGBA{r, g, b, a}), image.Point{}, dst, image.Point{}, draw.Src)
		}
		i.raster, i.ink, i.lastScale = dst, ink, i.scale
	}
	c.DrawImage(i.raster, geometry.Pt(center.X-size/2, center.Y-size/2))
}

type actionView struct {
	externalTip bool
	selected    ReadonlyValue[bool]
	controlPainter
	style       ButtonStyle
	size        button.Size
	icon        iconImage
	destructive bool
	measure     float32
	tip         hoverTip
	custom      func(widget.Canvas, button.PaintState)
	bindings    []TextBinding
}

type styledAction struct {
	*button.Widget
	view  *actionView
	label func() string
}

func newAction(v *actionView, label func() string, options ...button.Option) *styledAction {
	return &styledAction{button.New(append(options, button.PainterOpt(v))...), v, label}
}

func (a *styledAction) Mount(ctx widget.Context) {
	a.Widget.Mount(ctx)
	if scheduler := ctx.Scheduler(); scheduler != nil {
		for _, binding := range a.view.bindings {
			if binding.bind != nil {
				a.AddBinding(binding.bind(a, scheduler))
			}
		}
	}
}

func (a *styledAction) AccessibilityRole() a11y.Role        { return a11y.RoleButton }
func (a *styledAction) AccessibilityLabel() string          { return a.label() }
func (a *styledAction) AccessibilityHint() string           { return "" }
func (a *styledAction) AccessibilityValue() string          { return "" }
func (a *styledAction) AccessibilityActions() []a11y.Action { return []a11y.Action{a11y.ActionClick} }
func (a *styledAction) AccessibilityState() a11y.State {
	return a11y.State{Disabled: !a.IsFocusable(), Focused: a.IsFocused(), Selected: a.view.selected != nil && a.view.selected.Get()}
}

func (a *styledAction) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	v := a.view
	v.icon.scale = ctx.Scale()
	if v.custom != nil {
		return a.Widget.Layout(ctx, c)
	}
	s := v.style
	width := v.measure
	if width == 0 {
		width = float32(utf8.RuneCountInString(a.label())) * v.ButtonFontSize(v.size) * .62
	}
	if s.IconOnly {
		width = 0
	}
	if v.icon.src != nil {
		if s.Above || s.IconOnly {
			width = max(width, v.iconSize())
		} else {
			width += v.iconSize() + s.Gap
		}
	}
	return c.Constrain(geometry.Sz(max(s.MinWidth, width+32), v.ButtonHeight(v.size)))
}

func (a *styledAction) Draw(ctx widget.Context, c widget.Canvas) {
	v := a.view
	if v.custom == nil && !v.style.IconOnly {
		width := measureLabel(c, a.label(), v.font())
		if width != v.measure {
			v.measure = width
			a.MarkNeedsLayout()
		}
	}
	a.Widget.Draw(ctx, c)
}

type actionContext struct {
	widget.Context
	target widget.Widget
}

func (c actionContext) RequestFocus(widget.Widget) { c.Context.RequestFocus(c.target) }
func (a *styledAction) Event(ctx widget.Context, e event.Event) bool {
	if a.view.style.IconOnly && !a.view.externalTip {
		a.view.tip.text = a.label()
	}
	a.view.tip.event(ctx, e, a.ScreenBounds())
	return a.Widget.Event(actionContext{ctx, a}, e)
}

func (a *styledAction) GestureHitTest(pos geometry.Point) []gesture.Recognizer {
	if !a.IsFocusable() {
		return nil
	}
	return a.Widget.GestureHitTest(pos)
}

func (a *styledAction) Unmount() { a.view.tip.close(); a.Widget.Unmount() }

type hoverTip struct {
	options TooltipOptions
	text    string
	popup   *labelTip
}

// A text tooltip must remain readable even when the path is wider than the window.
type labelTip struct {
	timer *time.Timer
	ready atomic.Bool
	*primitives.TextWidget
	owner   *hoverTip
	manager widget.OverlayManager
	anchor  geometry.Rect
}

func (t *hoverTip) event(ctx widget.Context, e event.Event, b geometry.Rect) {
	m, ok := e.(*event.MouseEvent)
	if !ok {
		return
	}
	switch m.MouseType {
	case event.MouseEnter:
		if t.options.Text != nil {
			t.text = t.options.Text.Get()
		}
		if t.text == "" || t.popup != nil || ctx.OverlayManager() == nil {
			return
		}
		tip := &labelTip{TextWidget: primitives.Text(t.text), owner: t, manager: ctx.OverlayManager(), anchor: b}
		if t.options.Text != nil {
			tip.ContentSignal(t.options.Text)
		}
		if scheduler := ctx.Scheduler(); scheduler != nil && t.options.Delay > 0 {
			tip.timer = time.AfterFunc(t.options.Delay, func() { tip.ready.Store(true); scheduler.MarkDirty(tip) })
		}
		t.popup = tip
		tip.manager.PushOverlay(tip, t.close)
	case event.MouseLeave:
		if !b.Contains(m.Position) {
			t.close()
		}
	case event.MousePress:
		t.close()
	}
}

func (t *hoverTip) close() {
	if p := t.popup; p != nil {
		if p.timer != nil {
			p.timer.Stop()
		}
		t.popup = nil
		p.manager.RemoveOverlay(p)
	}
}

func (p *labelTip) Event(_ widget.Context, e event.Event) bool {
	switch m := e.(type) {
	case *event.MouseEvent:
		if m.MouseType == event.MousePress || !p.anchor.Contains(m.Position) {
			p.owner.close()
		}
	case *event.WheelEvent, *event.KeyEvent:
		p.owner.close()
	}
	return false
}

func (p *labelTip) Draw(ctx widget.Context, c widget.Canvas) {
	if p.timer != nil && !p.ready.Load() || p.Content() == "" {
		return
	}
	window := ctx.WindowSize()
	limit := max(1, window.Width-36)
	f := widget.TextStyle{FontSize: 13, Color: widget.ColorWhite}
	var lines []string
	var width float32
	for rest := []rune(p.Content()); len(rest) > 0; {
		n := sort.Search(len(rest), func(i int) bool { return measureLabel(c, string(rest[:i+1]), f) > limit })
		n = max(n, 1)
		line := string(rest[:n])
		rest = rest[n:]
		lines = append(lines, line)
		width = max(width, measureLabel(c, line, f))
	}
	size := geometry.Sz(width+16, float32(len(lines))*18+10)
	pos := popover.CalculatePosition(p.owner.options.placement(), p.anchor, size, window, 4)
	b := geometry.FromPointSize(pos, size)
	p.SetBounds(b)
	c.DrawRoundRect(b, widget.ColorBlack, 5)
	for i, line := range lines {
		drawLabel(c, line, geometry.NewRect(pos.X+8, pos.Y+5+18*float32(i), width, 18), f)
	}
}

func (v *actionView) iconSize() float32 {
	if v.style.IconSize > 0 {
		return v.style.IconSize
	}
	return 20
}

func (v *actionView) ButtonFontSize(size button.Size) float32 {
	if v.style.LabelSize > 0 {
		return v.style.LabelSize
	}
	return v.controlPainter.ButtonFontSize(size)
}

func (v *actionView) ButtonHeight(size button.Size) float32 {
	if v.style.Height > 0 {
		return v.style.Height
	}
	h := v.controlPainter.ButtonHeight(size)
	if v.icon.src != nil {
		h = max(h, v.iconSize()+8)
		if v.style.Above && !v.style.IconOnly {
			h += v.ButtonFontSize(size) + v.style.Gap
		}
	}
	return h
}

func (v *actionView) font() widget.TextStyle {
	return labelFont(v.current().tokens, v.ButtonFontSize(v.size), v.style.Bold)
}

func labelFont(t AppearanceSnapshot, size float32, bold bool) widget.TextStyle {
	f := widget.TextStyle{FontSize: size, Bold: bold, Color: t.Text, Align: widget.TextAlignCenter}
	if !bold {
		f.FontFamily = t.SansSerif
	}
	return f
}

func measureLabel(c widget.Canvas, s string, f widget.TextStyle) float32 {
	if d, ok := c.(widget.StyledTextDrawer); ok {
		return d.MeasureStyledText(s, f)
	}
	return c.MeasureText(s, f.FontSize, f.Bold)
}

func drawLabel(c widget.Canvas, s string, b geometry.Rect, f widget.TextStyle) {
	if d, ok := c.(widget.StyledTextDrawer); ok {
		d.DrawStyledText(s, b, f)
		return
	}
	c.DrawText(s, b, f.FontSize, f.Color, f.Bold, f.Align)
}

func (v *actionView) PaintButton(c widget.Canvas, s button.PaintState) {
	if v.selected != nil {
		if v.selected.Get() {
			s.Variant = button.Filled
		} else if s.Variant == button.Filled {
			s.Variant = button.Outlined
		}
	}
	if v.custom != nil {
		v.custom(c, s)
		return
	}
	t := v.current().tokens
	colors := t.Colors
	bg, fg := t.Surface, t.Text
	hover, pressed := colors.SecondaryHover, colors.SecondaryPressed
	pair := colors.Secondary
	if s.Variant == button.Filled {
		bg, fg = t.Accent, t.OnAccent
		pair = colors.Primary
		hover, pressed = colors.PrimaryHover, colors.PrimaryPressed
	}
	if v.destructive {
		bg, fg = t.Error, contrastingInk(t.Error)
		pair, hover, pressed = ColorPair{}, ColorPair{}, ColorPair{}
	}
	bg, fg = orColor(pair.Background, bg), orColor(pair.Foreground, fg)
	switch {
	case s.Disabled:
		bg, fg = orColor(colors.Disabled.Background, t.Surface), orColor(colors.Disabled.Foreground, t.MutedText)
	case s.Pressed:
		bg, fg = orColor(pressed.Background, bg.Lerp(fg, .16)), orColor(pressed.Foreground, fg)
	case s.Hovered:
		bg, fg = orColor(hover.Background, bg.Lerp(fg, .08)), orColor(hover.Foreground, fg)
	}
	b := s.Bounds
	r := t.ControlRadius
	c.DrawRoundRect(b, bg, r)
	if s.Disabled || s.Variant == button.Outlined {
		c.StrokeRoundRect(b, t.Divider, r, 1)
	}
	if s.Focused {
		c.StrokeRoundRect(b.Expand(3), t.FocusRing, r+3, 2)
	}
	f := v.font()
	f.Color = fg
	center := b.Center()
	c.PushClip(b)
	defer c.PopClip()
	if v.icon.src != nil {
		size := min(v.iconSize(), b.Height(), b.Width())
		if v.style.IconOnly {
			v.icon.draw(c, center, size, fg, v.style.FullColor)
			return
		}
		if v.style.Above {
			y := center.Y - (f.FontSize+v.style.Gap)/2
			if v.style.BaselineInset > 0 {
				center.Y = b.Max.Y - v.style.BaselineInset - f.FontSize*.35
				y = (b.Min.Y + center.Y - f.FontSize/2 - v.style.Gap) / 2
			} else {
				center.Y += (size + v.style.Gap) / 2
			}
			v.icon.draw(c, geometry.Pt(center.X, y), size, fg, v.style.FullColor)
		} else {
			v.icon.draw(c, geometry.Pt(center.X-(v.measure+v.style.Gap)/2, center.Y), size, fg, v.style.FullColor)
			center.X += (size + v.style.Gap) / 2
		}
	}
	drawLabel(c, s.Text, b.WithCenter(center), f)
}
