package yui

import (
	"fmt"
	"image"
	"slices"
	"sort"
	"strings"

	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/core/progress"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
	"golang.org/x/image/draw"
)

// TextBinding tells a formatted text component when to refresh its layout.
type TextBinding struct {
	bind func(widget.Widget, widget.SchedulerRef) widget.Unbinder
}

// Observe refreshes a formatted text component when value changes.
func Observe[T any](value state.ReadonlySignal[T]) TextBinding {
	return TextBinding{bind: func(w widget.Widget, scheduler widget.SchedulerRef) widget.Unbinder {
		return state.BindToSchedulerLayout(value, w, scheduler)
	}}
}

// TextBuilder configures text and its typography.
type TextBuilder struct {
	text                  func() string
	bindings              []TextBinding
	size                  int
	bold, monospace       bool
	middle, helper, muted bool
	activate              func()
	tone                  func() StatusTone
}

// Text displays static text.
func Text(text string) *TextBuilder { return TextFunc(func() string { return text }) }

// TextFunc displays text derived from the supplied observations.
func TextFunc(text func() string, bindings ...TextBinding) *TextBuilder {
	return &TextBuilder{text: text, bindings: slices.Clone(bindings)}
}

// Size sets the text size in logical pixels.
func (t *TextBuilder) Size(size int) *TextBuilder { t.size = size; return t }

// Bold applies bold text styling.
func (t *TextBuilder) Bold() *TextBuilder { t.bold = true; return t }

// Monospace selects a fixed-width typeface.
func (t *TextBuilder) Monospace() *TextBuilder { t.monospace = true; return t }

// MiddleEllipsis shortens a single line and shows its full value on hover.
func (t *TextBuilder) MiddleEllipsis() *TextBuilder { t.middle = true; return t }

// OnActivate makes the text a keyboard-accessible action.
func (t *TextBuilder) OnActivate(fn func()) *TextBuilder { t.activate = fn; return t }

// Helper uses the helper foreground on tinted surfaces.
func (t *TextBuilder) Helper() *TextBuilder { t.helper = true; return t }

// Muted uses the secondary text foreground.
func (t *TextBuilder) Muted() *TextBuilder { t.muted = true; return t }

// Build snapshots the text presentation.
func (t *TextBuilder) Build() (Node, error) {
	snapshot := *t
	if snapshot.monospace {
		if err := registerCodeFont(); err != nil {
			return Node{}, fmt.Errorf("load monospace font: %w", err)
		}
	}
	return nativeFactory(func(p painters) widget.Widget {
		text := primitives.TextFn(snapshot.text)
		if snapshot.size > 0 {
			text.FontSize(float32(snapshot.size))
		}
		if snapshot.bold {
			text.Bold()
		}
		if snapshot.middle {
			text.MaxLines(1)
		}
		label := &observedText{TextWidget: text, config: snapshot, appearance: AppearanceContext{p}}
		if snapshot.activate == nil {
			return label
		}
		v := &actionView{controlPainter: controlPainter{p}, bindings: snapshot.bindings}
		v.style.LabelSize = float32(snapshot.size)
		if snapshot.tone != nil {
			v.style.Height = 28
		}
		v.custom = func(c widget.Canvas, s button.PaintState) {
			label.paint(c, s.Bounds, s.Hovered, s.Pressed, &v.tip)
			if s.Focused {
				c.StrokeRoundRect(s.Bounds.Expand(2), p.current().tokens.FocusRing, 5, 2)
			}
		}
		return newAction(v, snapshot.text, button.TextFn(snapshot.text), button.OnClick(snapshot.activate))
	}).Build()
}

type observedText struct {
	*primitives.TextWidget
	config      TextBuilder
	appearance  AppearanceContext
	tip         hoverTip
	customColor bool
}

func (t *observedText) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	style := t.appearance.Snapshot()
	if t.config.size <= 0 {
		t.FontSize(style.BodySize)
	}
	if t.config.monospace {
		t.FontFamily(style.Monospace)
	} else if !t.config.bold {
		t.FontFamily(style.SansSerif)
	}
	if t.config.helper {
		t.Color(orColor(style.Colors.Helper, style.MutedText))
	} else if t.config.muted {
		t.Color(style.MutedText)
	} else if style.Colors.Text.A != 0 || t.customColor {
		t.Color(style.Text)
		t.customColor = true
	}
	if t.config.tone != nil {
		return limits.Constrain(geometry.Sz(float32(len([]rune(t.Content())))*8+24, 28))
	}
	return t.TextWidget.Layout(ctx, limits)
}

func (t *observedText) Event(ctx widget.Context, e event.Event) bool {
	t.tip.event(ctx, e, t.ScreenBounds())
	return false
}
func (t *observedText) Unmount() { t.tip.close(); t.TextWidget.Unmount() }
func (t *observedText) Draw(ctx widget.Context, c widget.Canvas) {
	if !t.config.middle && t.config.tone == nil {
		t.TextWidget.Draw(ctx, c)
		return
	}
	t.paint(c, t.Bounds(), false, false, &t.tip)
}

func (t *observedText) paint(c widget.Canvas, b geometry.Rect, hovered, pressed bool, tip *hoverTip) {
	style := t.appearance.Snapshot()
	cfg := t.config
	size := float32(cfg.size)
	if size <= 0 {
		size = style.BodySize
	}
	f := labelFont(style, size, cfg.bold)
	f.Align = widget.TextAlignLeft
	if cfg.monospace {
		f.FontFamily = style.Monospace
	}
	if cfg.muted {
		f.Color = style.MutedText
	}
	if cfg.helper {
		f.Color = orColor(style.Colors.Helper, style.MutedText)
	}
	if cfg.tone != nil {
		pair := statusColors(style, cfg.tone())
		if pressed {
			pair.Background = pair.Background.Lerp(pair.Foreground, .16)
		} else if hovered {
			pair.Background = pair.Background.Lerp(pair.Foreground, .08)
		}
		b = geometry.FromCenter(b.Center(), geometry.Sz(min(b.Width(), measureLabel(c, t.Content(), f)+24), min(28, b.Height())))
		c.DrawRoundRect(b, pair.Background, 14)
		f.Color, f.Align = pair.Foreground, widget.TextAlignCenter
	} else if hovered || pressed {
		f.Color = style.Accent
	}
	text := t.Content()
	tip.text = ""
	if cfg.middle && measureLabel(c, text, f) > b.Width() {
		tip.text = text
		text = shortenMiddle(text, func(v string) bool { return measureLabel(c, v, f) <= b.Width() })
	}
	c.PushClip(b)
	drawLabel(c, text, b, f)
	c.PopClip()
}

// Keep a complete basename when it fits, then split remaining space between both ends.
func shortenMiddle(text string, fits func(string) bool) string {
	r := []rune(text)
	if len(r) == 0 || !fits("…") {
		return ""
	}
	if i := strings.LastIndexAny(text, "/\\"); i >= 0 && fits("…"+text[i+1:]) {
		tail := "…" + text[i+1:]
		prefix := []rune(text[:i])
		n := sort.Search(len(prefix)+1, func(n int) bool { return !fits(string(prefix[:n]) + tail) })
		return string(prefix[:n-1]) + tail
	}
	candidate := func(n int) string { return string(r[:n/2]) + "…" + string(r[len(r)-(n+1)/2:]) }
	n := sort.Search(len(r), func(n int) bool { return !fits(candidate(n)) })
	return candidate(n - 1)
}

func (t *observedText) Mount(ctx widget.Context) {
	if scheduler := ctx.Scheduler(); scheduler != nil {
		for _, b := range t.config.bindings {
			if b.bind != nil {
				t.AddBinding(b.bind(t, scheduler))
			}
		}
	}
}

// Badge displays a count, capped visually at 99.
func Badge(count state.ReadonlySignal[int], showZero bool) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return badge.New(badge.CountReadonlySignal(count), badge.ShowZero(showZero), badge.Max(99),
			badge.PainterOpt(controlPainter{p}))
	})
}

// Chip displays a selectable chip with a two-way selection.
func Chip(label string, selected Value[bool], onChange func(bool)) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return chip.New(chip.Label(label), chip.Selectable(true), chip.SelectedSignal(selected),
			chip.OnSelectedChanged(onChange), chip.PainterOpt(controlPainter{p}))
	})
}

// Indicator displays circular progress or an indeterminate activity spinner.
func Indicator(size int, value state.ReadonlySignal[float64], indeterminate bool) Component {
	return nativeFactory(func(p painters) widget.Widget {
		indicator := progress.New(progress.Size(float32(size)), progress.ValueReadonlySignal(value), progress.Indeterminate(indeterminate),
			progress.PainterOpt(controlPainter{p}))
		if !indeterminate {
			return indicator
		}
		return &appearanceSpinner{Widget: indicator, appearance: AppearanceContext{p}}
	})
}

type appearanceSpinner struct {
	*progress.Widget
	appearance AppearanceContext
}

func (s *appearanceSpinner) Draw(ctx widget.Context, canvas widget.Canvas) {
	if s.appearance.Snapshot().ReducedMotion {
		ctx = staticSpinnerContext{ctx}
	}
	s.Widget.Draw(ctx, canvas)
}

type staticSpinnerContext struct{ widget.Context }

func (staticSpinnerContext) ScheduleAnimationFrame() {}

// Image displays a cover-cropped raster image with accessible alternative text.
func Image(src image.Image, alt string, maxWidth, maxHeight, radius int) Component {
	return Native(func() widget.Widget {
		return &rasterView{ImageWidget: primitives.Image(nil).Alt(alt), source: src,
			maxWidth: float32(maxWidth), maxHeight: float32(maxHeight), radius: float32(radius)}
	})
}

type rasterView struct {
	*primitives.ImageWidget
	source                      image.Image
	scaled                      *image.RGBA
	maxWidth, maxHeight, radius float32
}

func (a *rasterView) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	if a.source == nil || a.source.Bounds().Empty() {
		return c.Constrain(geometry.Size{})
	}
	src := a.source.Bounds()
	width := min(a.maxWidth, c.MaxWidth)
	size := c.Constrain(geometry.Sz(width, min(width*float32(src.Dy())/float32(src.Dx()), a.maxHeight)))
	a.SetBounds(geometry.FromPointSize(a.Bounds().Min, size))
	dst := image.Rect(0, 0, int(size.Width), int(size.Height))
	if dst.Empty() {
		a.scaled = nil
		return size
	}
	if a.scaled == nil || a.scaled.Bounds() != dst {
		a.scaled = image.NewRGBA(dst)
		if h := src.Dx() * dst.Dy() / dst.Dx(); h < src.Dy() {
			src.Min.Y += (src.Dy() - h) / 2
			src.Max.Y = src.Min.Y + h
		} else if w := src.Dy() * dst.Dx() / dst.Dy(); w < src.Dx() {
			src.Min.X += (src.Dx() - w) / 2
			src.Max.X = src.Min.X + w
		}
		draw.ApproxBiLinear.Scale(a.scaled, dst, a.source, src, draw.Src, nil)
	}
	return size
}

func (a *rasterView) Draw(_ widget.Context, canvas widget.Canvas) {
	if a.scaled == nil {
		return
	}
	canvas.PushClipRoundRect(a.Bounds(), a.radius)
	canvas.DrawImage(a.scaled, a.Bounds().Min)
	canvas.PopClip()
}
