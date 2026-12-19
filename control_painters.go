package yui

import (
	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/progress"
	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/theme/cupertino"
	"github.com/gogpu/ui/theme/devtools"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
	"math"
)

// controlPainters holds the GoGPU painters selected for one appearance snapshot.
type controlPainters struct {
	button interface {
		button.Painter
		button.LayoutMetrics
	}
	textfield interface {
		textfield.Painter
		textfield.LayoutMetrics
	}
	checkbox interface {
		checkbox.Painter
		checkbox.LayoutMetrics
	}
	dropdown dropdown.Painter
	radio    interface {
		radio.Painter
		radio.LayoutMetrics
	}
	slider interface {
		slider.Painter
		slider.LayoutMetrics
	}
	chip interface {
		chip.Painter
		chip.LayoutMetrics
	}
	badge      badge.Painter
	scrollview scrollview.Painter
	tabview    tabview.Painter
	dialog     interface {
		dialog.Painter
		dialog.LayoutMetrics
	}
}

func (p *resolvedAppearance) setControlPainters() {
	p.button = material3.ButtonPainter{Theme: p.material}
	p.textfield = material3.TextFieldPainter{Theme: p.material}
	p.checkbox = material3.CheckboxPainter{Theme: p.material}
	p.dropdown = material3.DropdownPainter{Theme: p.material}
	p.radio = material3.RadioPainter{Theme: p.material}
	p.slider = material3.SliderPainter{Theme: p.material}
	p.chip = material3.ChipPainter{Theme: p.material}
	p.badge = material3.BadgePainter{Theme: p.material}
	p.scrollview = material3.ScrollbarPainter{Theme: p.material}
	p.tabview = material3.TabViewPainter{Theme: p.material}
	p.dialog = material3.DialogPainter{Theme: p.material}
	if p.fluent != nil {
		p.button = fluent.ButtonPainter{Theme: p.fluent}
		p.textfield = fluent.TextFieldPainter{Theme: p.fluent}
		p.checkbox = fluent.CheckboxPainter{Theme: p.fluent}
		p.dropdown = fluent.DropdownPainter{Theme: p.fluent}
		p.radio = fluent.RadioPainter{Theme: p.fluent}
		p.slider = fluent.SliderPainter{Theme: p.fluent}
		p.chip = fluent.ChipPainter{Theme: p.fluent}
		p.badge = fluent.BadgePainter{Theme: p.fluent}
		p.scrollview = fluent.ScrollbarPainter{Theme: p.fluent}
		p.tabview = fluent.TabViewPainter{Theme: p.fluent}
		p.dialog = fluent.DialogPainter{Theme: p.fluent}
	}
	if p.cupertino != nil {
		p.button = cupertino.ButtonPainter{Theme: p.cupertino}
		p.textfield = cupertino.TextFieldPainter{Theme: p.cupertino}
		p.checkbox = cupertino.CheckboxPainter{Theme: p.cupertino}
		p.dropdown = cupertino.DropdownPainter{Theme: p.cupertino}
		p.radio = cupertino.RadioPainter{Theme: p.cupertino}
		p.slider = cupertino.SliderPainter{Theme: p.cupertino}
		p.chip = cupertino.ChipPainter{Theme: p.cupertino}
		p.badge = cupertino.BadgePainter{Theme: p.cupertino}
		p.scrollview = cupertino.ScrollbarPainter{Theme: p.cupertino}
		p.tabview = cupertino.TabViewPainter{Theme: p.cupertino}
		p.dialog = cupertino.DialogPainter{Theme: p.cupertino}
	}
	if p.devtools != nil {
		p.button = devtools.ButtonPainter{Theme: p.devtools}
		p.textfield = devtools.TextFieldPainter{Theme: p.devtools}
		p.checkbox = devtools.CheckboxPainter{Theme: p.devtools}
		p.dropdown = devtools.DropdownPainter{Theme: p.devtools}
		p.radio = devtools.RadioPainter{Theme: p.devtools}
		p.slider = devtools.SliderPainter{Theme: p.devtools}
		p.chip = devtools.ChipPainter{Theme: p.devtools}
		p.badge = devtools.BadgePainter{Theme: p.devtools}
		p.scrollview = devtools.ScrollbarPainter{Theme: p.devtools}
		p.tabview = devtools.TabViewPainter{Theme: p.devtools}
		p.dialog = devtools.DialogPainter{Theme: p.devtools}
	}
}

// controlPainter delegates to the current snapshot without replacing mounted controls.
type controlPainter struct{ painters }

type buttonAppearance struct {
	controlPainter
	explicit, destructive bool
}

func (p buttonAppearance) PaintButton(canvas widget.Canvas, state button.PaintState) {
	style := p.current()
	if style.tokens.Profile == Windows11 && !p.explicit {
		state.Variant = button.Outlined
	}
	colors := style.tokens.Colors
	if state.Variant == button.Filled && colors.Primary != (ColorPair{}) || state.Variant == button.Outlined && colors.Secondary != (ColorPair{}) {
		view := actionView{controlPainter: p.controlPainter, destructive: p.destructive, size: state.Size}
		view.PaintButton(canvas, state)
		return
	}
	p.paintButton(canvas, state, p.destructive)
}

func (p controlPainter) PaintProgress(canvas widget.Canvas, state progress.PaintState) {
	style := p.current()
	tokens := style.tokens
	if tokens.ReducedMotion && state.Indeterminate {
		state.Rotation, state.AnimationPhase = 0, .5
		state.ArcStartAngle, state.ArcSweepAngle = progress.ComputeArcAngles(.5, 0)
	}
	if style.devtools != nil {
		devtools.ProgressPainter{Theme: style.devtools}.PaintProgress(canvas, state)
		return
	}
	if tokens.Profile == Material {
		material3.ProgressPainter{Theme: style.material}.PaintProgress(canvas, state)
		return
	}
	state.ColorScheme = progress.ProgressColorScheme{Indicator: tokens.Accent, Track: tokens.Outline,
		Label: tokens.Text, DisabledIndicator: tokens.MutedText, DisabledTrack: tokens.Divider}
	progress.DefaultPainter{}.PaintProgress(canvas, state)
}

func (p controlPainter) PaintProgressBar(canvas widget.Canvas, state progressbar.PaintState) {
	style := p.current()
	tokens := style.tokens
	if tokens.Profile == Material && tokens.Metrics.ProgressHeight == 0 && tokens.Metrics.ProgressRadius == 0 && tokens.Colors.ProgressTrack.A == 0 {
		material3.ProgressBarPainter{Theme: style.material}.PaintProgressBar(canvas, state)
		return
	}
	if tokens.Profile == Windows11 {
		if tokens.Metrics.ProgressHeight == 0 {
			state.BarHeight = 4
		}
		if tokens.Metrics.ProgressRadius == 0 {
			state.Radius = 2
		}
	}
	state.ColorScheme = progressbar.ProgressBarColorScheme{Bar: tokens.Accent, Track: orColor(tokens.Colors.ProgressTrack, tokens.Outline),
		Label: tokens.Text, DisabledBar: tokens.MutedText, DisabledTrack: tokens.Divider}
	progressbar.DefaultPainter{}.PaintProgressBar(canvas, state)
}

func (p controlPainter) PaintButton(canvas widget.Canvas, state button.PaintState) {
	p.paintButton(canvas, state, false)
}

func (p controlPainter) paintButton(canvas widget.Canvas, state button.PaintState, destructive bool) {
	style := p.current()
	tokens := style.tokens
	if tokens.Profile == Windows11 || destructive {
		fill, ink := tokens.Accent, tokens.OnAccent
		if destructive {
			fill, ink = tokens.Error, contrastingInk(tokens.Error)
		}
		focus := tokens.FocusRing
		if state.Variant == button.Filled {
			focus = ink
		}
		state.ColorScheme = button.ButtonColorScheme{
			FilledBg: fill, FilledFg: ink, OutlinedBorder: tokens.Outline,
			TextBgHover: tokens.Surface.Lerp(tokens.Text, .1), TonalBg: tokens.Selection,
			TonalFg: tokens.Text, Primary: tokens.Text, FocusRing: focus,
			DisabledBg: tokens.Surface.Lerp(tokens.Text, .08), DisabledFg: tokens.MutedText.WithAlpha(.55),
		}
	}
	style.button.PaintButton(canvas, state)
}

func contrastingInk(color widget.Color) widget.Color {
	linear := func(channel float32) float64 {
		if channel <= .04045 {
			return float64(channel) / 12.92
		}
		return math.Pow((float64(channel)+.055)/1.055, 2.4)
	}
	luminance := .2126*linear(color.R) + .7152*linear(color.G) + .0722*linear(color.B)
	if luminance > .179 {
		return widget.ColorBlack
	}
	return widget.ColorWhite
}

func (p controlPainter) ButtonHeight(size button.Size) float32 {
	if style := p.current(); style.tokens.Profile == Windows11 && size == button.Medium {
		return style.tokens.ControlHeight
	}
	return p.current().button.ButtonHeight(size)
}

func (p controlPainter) ButtonPadding(size button.Size) (paddingX, paddingY float32) {
	return p.current().button.ButtonPadding(size)
}

func (p controlPainter) ButtonFontSize(size button.Size) float32 {
	return p.current().button.ButtonFontSize(size)
}

func (p controlPainter) ButtonRadius() float32 {
	return p.current().button.ButtonRadius()
}

func (p controlPainter) PaintTextField(canvas widget.Canvas, state *textfield.PaintState) {
	style := p.current()
	style.textfield.PaintTextField(canvas, state)
	if style.tokens.Profile == Windows11 && state.HasError && state.Focused && !state.Disabled {
		bounds := state.Bounds.Inset(geometry.UniformInsets(2))
		canvas.StrokeRoundRect(bounds, style.tokens.FocusRing, max(0, style.tokens.ControlRadius-2), 1)
	}
}

func (p controlPainter) ContentPadding() (horizontal, vertical float32) {
	if style := p.current(); style.tokens.Profile == Windows11 {
		return 10, style.tokens.FieldPadding
	}
	return p.current().textfield.ContentPadding()
}

func (p controlPainter) TextFieldFontSize() float32 {
	return p.current().textfield.TextFieldFontSize()
}

func (p controlPainter) TextFieldCursorWidth() float32 {
	return p.current().textfield.TextFieldCursorWidth()
}

func (p controlPainter) TextFieldCornerRadius() float32 {
	return p.current().textfield.TextFieldCornerRadius()
}

func (p controlPainter) PaintCheckbox(canvas widget.Canvas, state checkbox.PaintState) {
	p.current().checkbox.PaintCheckbox(canvas, state)
}

func (p controlPainter) CheckboxBoxSize() float32 {
	return p.current().checkbox.CheckboxBoxSize()
}

func (p controlPainter) CheckboxLabelGap() float32 {
	return p.current().checkbox.CheckboxLabelGap()
}

func (p controlPainter) CheckboxFontSize() float32 {
	return p.current().checkbox.CheckboxFontSize()
}

func (p controlPainter) PaintTrigger(canvas widget.Canvas, state *dropdown.TriggerPaintState) {
	p.current().dropdown.PaintTrigger(canvas, state)
}

func (p controlPainter) PaintMenu(canvas widget.Canvas, state *dropdown.MenuPaintState) {
	p.current().dropdown.PaintMenu(canvas, state)
}

func (p controlPainter) PaintRadio(canvas widget.Canvas, state radio.PaintState) {
	p.current().radio.PaintRadio(canvas, state)
}

func (p controlPainter) RadioCircleRadius() float32 {
	return p.current().radio.RadioCircleRadius()
}

func (p controlPainter) RadioLabelGap() float32 {
	return p.current().radio.RadioLabelGap()
}

func (p controlPainter) RadioFontSize() float32 {
	return p.current().radio.RadioFontSize()
}

func (p controlPainter) RadioItemPadding() float32 {
	return p.current().radio.RadioItemPadding()
}

func (p controlPainter) PaintSlider(canvas widget.Canvas, state slider.PaintState) {
	p.current().slider.PaintSlider(canvas, state)
}

func (p controlPainter) SliderThumbRadius() float32 {
	return p.current().slider.SliderThumbRadius()
}

func (p controlPainter) SliderTrackHeight() float32 {
	return p.current().slider.SliderTrackHeight()
}

func (p controlPainter) PaintChip(canvas widget.Canvas, state chip.PaintState) {
	p.current().chip.PaintChip(canvas, state)
}

func (p controlPainter) ChipFontSize() float32 {
	return p.current().chip.ChipFontSize()
}

func (p controlPainter) ChipMinWidth() float32 {
	return p.current().chip.ChipMinWidth()
}

func (p controlPainter) ChipPadding() float32 {
	return p.current().chip.ChipPadding()
}

func (p controlPainter) ChipRadius() float32 {
	return p.current().chip.ChipRadius()
}

func (p controlPainter) PaintBadge(canvas widget.Canvas, state badge.PaintState) {
	p.current().badge.PaintBadge(canvas, state)
}

func (p controlPainter) PaintScrollbar(canvas widget.Canvas, state scrollview.PaintState) {
	p.current().scrollview.PaintScrollbar(canvas, state)
}

func (p controlPainter) PaintTabBar(canvas widget.Canvas, state tabview.PaintState) {
	p.current().tabview.PaintTabBar(canvas, state)
}

func (p controlPainter) PaintDialog(canvas widget.Canvas, state dialog.PaintState) {
	p.current().dialog.PaintDialog(canvas, state)
}

func (p controlPainter) DialogPadding() float32 {
	return p.current().dialog.DialogPadding()
}

func (p controlPainter) DialogTitleHeight() float32 {
	return p.current().dialog.DialogTitleHeight()
}

func (p controlPainter) DialogMaxWidth() float32 {
	return p.current().dialog.DialogMaxWidth()
}
