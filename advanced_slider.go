package yui

import (
	"math"
	"sort"

	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/widget"
)

// TrackStop places a color at a normalized position in [0,1].
type TrackStop struct {
	At    float32
	Color Color
}

// SliderOptions configures a horizontal slider. Shift uses FineFactor
// (default 0.1). Alt-click resets when Reset is non-nil.
type SliderOptions struct {
	OnStart, OnChange, OnEnd, OnCancel   func(float32)
	Reset                                *float32
	Wheel                                bool
	FineFactor, TrackHeight, ThumbRadius float32
	Track                                []TrackStop
}

// SliderWithOptions emits one start/end pair per drag or discrete edit.
// Escape and focus loss restore the initial value and emit cancel instead.
func SliderWithOptions(hint string, lo, hi, step float32, value Value[float32], o SliderOptions) Component {
	if !(o.FineFactor > 0 && o.FineFactor <= 1) {
		o.FineFactor = .1
	}
	o.Track = append([]TrackStop(nil), o.Track...)
	sort.SliceStable(o.Track, func(i, j int) bool { return o.Track[i].At < o.Track[j].At })
	if o.Reset != nil {
		reset := *o.Reset
		o.Reset = &reset
	}
	return nativeFactory(func(p painters) widget.Widget {
		a := &adjustableSlider{lo: lo, hi: hi, step: step, value: value, o: o}
		a.paint = adjustablePainter{controlPainter{p}, o, a}
		a.Widget = slider.New(slider.Min(lo), slider.Max(hi), slider.ValueSignal(value), slider.A11yHint(hint), slider.PainterOpt(a.paint))
		return a
	})
}

type adjustableSlider struct {
	*slider.Widget
	paint                       adjustablePainter
	lo, hi, step, initial       float32
	anchorX, anchorValue, lastX float32
	fine                        bool
	value                       Value[float32]
	o                           SliderOptions
	active                      bool
	capture                     widget.PointerCapturer
}

// Pointer editing is owned by Event, so the embedded recognizers must not
// also write unsnapped values to the signal.
func (a *adjustableSlider) GestureHitTest(geometry.Point) []gesture.Recognizer { return nil }

func (a *adjustableSlider) begin() {
	a.active = true
	a.initial = a.value.Get()
	if a.o.OnStart != nil {
		a.o.OnStart(a.initial)
	}
}
func (a *adjustableSlider) set(n float32) {
	n = max(a.lo, min(a.hi, n))
	if a.value.Get() == n {
		return
	}
	a.value.Set(n)
	if a.o.OnChange != nil {
		a.o.OnChange(n)
	}
}
func (a *adjustableSlider) finish(cancel bool) {
	if !a.active {
		return
	}
	a.active = false
	if a.capture != nil {
		a.capture.ReleasePointer(a)
		a.capture = nil
	}
	fn := a.o.OnEnd
	if cancel {
		a.set(a.initial)
		fn = a.o.OnCancel
	}
	if fn != nil {
		fn(a.value.Get())
	}
}
func (a *adjustableSlider) Unmount() { a.finish(true); a.Widget.Unmount() }
func (a *adjustableSlider) drag(x float32, fine bool) {
	r := a.paint.SliderThumbRadius()
	width := max(1, a.Bounds().Width()-2*r)
	span := a.hi - a.lo
	// Re-anchor on modifier transitions so changing precision mid-drag
	// never jumps back to the value from the start of the gesture.
	if fine != a.fine {
		a.anchorX, a.anchorValue, a.fine = a.lastX, a.value.Get(), fine
	}
	a.lastX = x
	delta := (x - a.anchorX) / width * span
	step := a.step
	if fine {
		delta *= a.o.FineFactor
		step *= a.o.FineFactor
	}
	if a.anchorValue+delta >= a.hi {
		a.set(a.hi)
		return
	}
	if step > 0 {
		delta = float32(math.Round(float64(delta/step))) * step
	}
	a.set(a.anchorValue + delta)
}
func (a *adjustableSlider) Event(ctx widget.Context, e event.Event) bool {
	if a.hi <= a.lo {
		return false
	}
	n := a.value.Get()
	step := a.step
	if step <= 0 {
		step = (a.hi - a.lo) / 100
	}
	if e.Modifiers().Has(event.ModShift) {
		step *= a.o.FineFactor
	}
	switch m := e.(type) {
	case *event.FocusEvent:
		if m.IsLost() {
			a.finish(true)
		}
		return a.Widget.Event(ctx, e)
	case *event.MouseEvent:
		switch {
		case m.IsPress() && m.IsLeftButton():
			ctx.RequestFocus(a)
			if m.Modifiers().Has(event.ModAlt) && a.o.Reset != nil {
				n = *a.o.Reset
				break
			}
			a.lastX = m.Position.X - a.Bounds().Min.X
			a.anchorX, a.anchorValue, a.fine = a.paint.SliderThumbRadius(), a.lo, false
			a.begin()
			if pc, ok := ctx.(widget.PointerCapturer); ok {
				a.capture = pc
				pc.CapturePointer(a)
			}
			a.drag(a.lastX, m.Modifiers().Has(event.ModShift))
			ctx.Invalidate()
			return true
		case m.IsMove() && a.active:
			a.drag(m.GlobalPosition.X-a.ScreenBounds().Min.X, m.Modifiers().Has(event.ModShift))
			ctx.Invalidate()
			return true
		case m.IsRelease() && m.IsLeftButton() && a.active:
			a.finish(false)
			ctx.Invalidate()
			return true
		case m.IsEnter() || m.IsLeave():
			return a.Widget.Event(ctx, e)
		default:
			return false
		}
	case *event.WheelEvent:
		if !a.o.Wheel || a.active || m.Delta.Y == 0 {
			return false
		}
		if m.Delta.Y < 0 {
			n += step
		} else {
			n -= step
		}
	case *event.KeyEvent:
		if m.KeyType != event.KeyPress && m.KeyType != event.KeyRepeat {
			return false
		}
		if a.active && m.Key == event.KeyEscape {
			a.finish(true)
			ctx.Invalidate()
			return true
		}
		if a.active || !ctx.IsFocused(a) {
			return false
		}
		switch m.Key {
		case event.KeyUp, event.KeyRight:
			n += step
		case event.KeyDown, event.KeyLeft:
			n -= step
		case event.KeyPageUp:
			n += 10 * step
		case event.KeyPageDown:
			n -= 10 * step
		case event.KeyHome:
			n = a.lo
		case event.KeyEnd:
			n = a.hi
		default:
			return false
		}
	default:
		return false
	}
	a.begin()
	a.set(n)
	a.finish(false)
	ctx.Invalidate()
	return true
}

type adjustablePainter struct {
	controlPainter
	o     SliderOptions
	owner *adjustableSlider
}

func (p adjustablePainter) SliderThumbRadius() float32 {
	if p.o.ThumbRadius > 0 {
		return p.o.ThumbRadius
	}
	return p.controlPainter.SliderThumbRadius()
}
func (p adjustablePainter) SliderTrackHeight() float32 {
	if p.o.TrackHeight > 0 {
		return p.o.TrackHeight
	}
	return p.controlPainter.SliderTrackHeight()
}
func trackColor(stops []TrackStop, x float32) Color {
	prev := stops[0]
	if x <= prev.At {
		return prev.Color
	}
	for _, next := range stops[1:] {
		if x < next.At {
			return prev.Color.Lerp(next.Color, (x-prev.At)/(next.At-prev.At))
		}
		prev = next
	}
	return prev.Color
}
func (p adjustablePainter) PaintSlider(c widget.Canvas, s slider.PaintState) {
	s.Dragging = p.owner.active
	if len(p.o.Track) == 0 && p.o.TrackHeight <= 0 && p.o.ThumbRadius <= 0 {
		p.controlPainter.PaintSlider(c, s)
		return
	}
	r, h := p.SliderThumbRadius(), p.SliderTrackHeight()
	t := p.current().tokens
	x, y := s.Bounds.Min.X+r, s.Bounds.Center().Y
	width := s.Bounds.Width() - 2*r
	if width <= 0 {
		return
	}
	if len(p.o.Track) == 0 {
		c.DrawRoundRect(geometry.NewRect(x, y-h/2, width, h), t.MutedText, h/2)
		c.DrawRoundRect(geometry.NewRect(x, y-h/2, width*s.Progress, h), t.Accent, h/2)
	} else {
		count := min(256, max(1, int(width)))
		for i := 0; i < count; i++ {
			at := float32(i) / float32(count)
			c.DrawRect(geometry.NewRect(x+at*width, y-h/2, width/float32(count)+.5, h), trackColor(p.o.Track, float32(i)/float32(max(1, count-1))))
		}
	}
	center := geometry.Pt(x+width*s.Progress, y)
	if s.Focused || s.Dragging || s.Hovered {
		c.DrawCircle(center, r+3, t.Text)
	}
	c.DrawCircle(center, r+1, t.Surface)
	c.DrawCircle(center, r, t.Accent)
}
