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
			checkbox.OnToggle(config.OnChange), checkbox.PainterOpt(controlPainter{p})}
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
		options := []dropdown.Option{dropdown.Items(items...), dropdown.Placeholder(placeholder), dropdown.A11yHint(hint),
			dropdown.PainterOpt(controlPainter{p})}
		if selected == nil {
			options = append(options, dropdown.OnChange(onChange))
		} else {
			options = append(options, dropdown.Selected(selected.Get()), dropdown.OnChange(func(index int, value string) {
				selected.Set(index)
				if onChange != nil {
					onChange(index, value)
				}
			}))
		}
		return &appearanceDropdown{Widget: dropdown.New(options...), selected: selected, appearance: AppearanceContext{p}}
	})
}

// The pinned widget invalidates on external signal changes but only copies the
// signal's value at construction. Keep its selected index current while mounted.
type appearanceDropdown struct {
	*dropdown.Widget
	selected   ReadonlyValue[int]
	appearance AppearanceContext
}

func (d *appearanceDropdown) Mount(ctx widget.Context) {
	d.Widget.Mount(ctx)
	if scheduler := ctx.Scheduler(); d.selected != nil && scheduler != nil {
		d.AddBinding(state.BindToScheduler(d.selected, d, scheduler))
	}
}

func (d *appearanceDropdown) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	if style := d.appearance.Snapshot(); style.Profile == Windows11 {
		limits = limits.TightenHeight(style.ControlHeight)
	}
	return d.Widget.Layout(ctx, limits)
}

func (d *appearanceDropdown) Draw(ctx widget.Context, canvas widget.Canvas) {
	d.syncSelection()
	d.Widget.Draw(ctx, canvas)
}

func (d *appearanceDropdown) Event(ctx widget.Context, e event.Event) bool {
	d.syncSelection()
	return d.Widget.Event(dropdownFocusContext{ctx, d}, e)
}

func (d *appearanceDropdown) syncSelection() {
	if d.selected != nil {
		d.SetSelectedIndex(d.selected.Get())
	}
}

type dropdownFocusContext struct {
	widget.Context
	dropdown *appearanceDropdown
}

func (c dropdownFocusContext) RequestFocus(widget.Widget) { c.Context.RequestFocus(c.dropdown) }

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
			radio.SelectedSignal(selected), radio.OnChange(onChange), radio.GroupPainter(controlPainter{p}))
	})
}

// Slider binds a value within a numeric range and optionally snaps it to a step.
func Slider(hint string, minValue, maxValue, step float32, value Value[float32], onChange func(float32)) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return &trackingSlider{Widget: slider.New(slider.Min(minValue), slider.Max(maxValue), slider.Step(step), slider.ValueSignal(value),
			slider.A11yHint(hint), slider.OnChange(onChange), slider.PainterOpt(controlPainter{p}))}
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
