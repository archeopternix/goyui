package yui

import (
	"slices"

	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// CheckboxOptions supplies optional checkbox state and callbacks.
type CheckboxOptions struct {
	Disabled, Indeterminate bool
	EnabledWhen             state.ReadonlySignal[bool]
	OnChange                func(bool)
}

// CheckboxWith creates a checkbox with explicit interaction options.
func CheckboxWith(label string, checked Value[bool], config CheckboxOptions) Component {
	return nativeFactory(func(p painters) widget.Widget {
		options := []checkbox.Option{checkbox.Label(label), checkbox.CheckedSignal(checked),
			checkbox.Disabled(config.Disabled), checkbox.Indeterminate(config.Indeterminate),
			checkbox.OnToggle(config.OnChange), checkbox.PainterOpt(p.check)}
		if !config.Disabled && config.EnabledWhen != nil {
			options = append(options, checkbox.DisabledReadonlySignal(invertedBool{config.EnabledWhen}))
		}
		return checkbox.New(options...)
	})
}

// DropdownWith creates a dropdown with an accessible hint and change callback.
func DropdownWith(placeholder, hint string, items []string, selected Value[int], onChange func(int, string)) Component {
	items = slices.Clone(items)
	return nativeFactory(func(p painters) widget.Widget {
		return dropdown.New(dropdown.Items(items...), dropdown.Placeholder(placeholder), dropdown.A11yHint(hint),
			dropdown.SelectedSignal(selected), dropdown.OnChange(onChange), dropdown.PainterOpt(p.selectItem))
	})
}

// RadioOption defines a stable ID and visible label in a radio group.
type RadioOption struct{ ID, Label string }

// Radio creates a horizontal group with a single selected ID.
func Radio(label string, options []RadioOption, selected Value[string], onChange func(string)) Component {
	items := make([]radio.ItemDef, 0, len(options))
	for _, option := range options {
		items = append(items, radio.ItemDef{Value: option.ID, Label: option.Label})
	}
	return nativeFactory(func(p painters) widget.Widget {
		return radio.NewGroup(radio.Items(items...), radio.DirectionOpt(radio.Horizontal), radio.GroupA11yLabel(label),
			radio.SelectedSignal(selected), radio.OnChange(onChange), radio.GroupPainter(material3.RadioPainter{Theme: p.material}))
	})
}

// Slider binds a value within a numeric range and optionally snaps it to a step.
func Slider(hint string, minValue, maxValue, step float32, value Value[float32], onChange func(float32)) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return &trackingSlider{Widget: slider.New(slider.Min(minValue), slider.Max(maxValue), slider.Step(step), slider.ValueSignal(value),
			slider.A11yHint(hint), slider.OnChange(onChange), slider.PainterOpt(material3.SliderPainter{Theme: p.material}))}
	})
}

type trackingSlider struct {
	*slider.Widget
	captured bool
	origin   geometry.Point
}

func (s *trackingSlider) Event(ctx widget.Context, e event.Event) bool {
	mouse, ok := e.(*event.MouseEvent)
	if !ok {
		return s.Widget.Event(ctx, e)
	}
	if s.captured {
		// Scroll and hover dispatch can send transitions during capture.
		// The native slider would reset its dragging state on MouseEnter.
		if mouse.MouseType == event.MouseEnter || mouse.MouseType == event.MouseLeave {
			return true
		}
		// Captured events bypass container transforms and arrive in window coordinates.
		local := *mouse
		local.Position = mouse.GlobalPosition.Sub(s.origin)
		e = &local
	} else if mouse.MouseType == event.MousePress {
		s.origin = mouse.GlobalPosition.Sub(mouse.Position)
	}
	return s.Widget.Event(sliderContext{Context: ctx, slider: s}, e)
}

type sliderContext struct {
	widget.Context
	slider *trackingSlider
}

func (c sliderContext) RequestFocus(widget.Widget) { c.Context.RequestFocus(c.slider) }

func (c sliderContext) InvalidateRect(rect geometry.Rect) {
	c.Context.InvalidateRect(geometry.Rect{Min: rect.Min.Add(c.slider.origin), Max: rect.Max.Add(c.slider.origin)})
}

func (c sliderContext) CapturePointer(widget.Widget) {
	if capture, ok := c.Context.(widget.PointerCapturer); ok {
		capture.CapturePointer(c.slider)
		c.slider.captured = true
	}
}

func (c sliderContext) ReleasePointer(widget.Widget) {
	if capture, ok := c.Context.(widget.PointerCapturer); ok {
		capture.ReleasePointer(c.slider)
	}
	c.slider.captured = false
}
