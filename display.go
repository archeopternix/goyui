package yui

import (
	"fmt"
	"image"
	"slices"

	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/core/progress"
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
	text            func() string
	bindings        []TextBinding
	size            int
	bold, monospace bool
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
		return &observedText{TextWidget: text, bindings: snapshot.bindings, appearance: AppearanceContext{p},
			monospace: snapshot.monospace, defaultSize: snapshot.size <= 0, bold: snapshot.bold}
	}).Build()
}

type observedText struct {
	*primitives.TextWidget
	bindings                     []TextBinding
	appearance                   AppearanceContext
	monospace, defaultSize, bold bool
}

func (t *observedText) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	style := t.appearance.Snapshot()
	if t.defaultSize {
		t.FontSize(style.BodySize)
	}
	if t.monospace {
		t.FontFamily(style.Monospace)
	} else if !t.bold {
		t.FontFamily(style.SansSerif)
	}
	return t.TextWidget.Layout(ctx, limits)
}

func (t *observedText) Mount(ctx widget.Context) {
	if scheduler := ctx.Scheduler(); scheduler != nil {
		for _, b := range t.bindings {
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
