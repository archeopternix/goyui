package yui

import (
	"slices"

	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/slider"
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
		return slider.New(slider.Min(minValue), slider.Max(maxValue), slider.Step(step), slider.ValueSignal(value),
			slider.A11yHint(hint), slider.OnChange(onChange), slider.PainterOpt(material3.SliderPainter{Theme: p.material}))
	})
}
