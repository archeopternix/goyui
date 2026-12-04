package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/radio"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/layout"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

type inputDemo struct {
	studio       *studio
	name, result yui.Value[string]
	checked      yui.Value[bool]
	choice       yui.Value[string]
	format       yui.Value[int]
	level        yui.Value[float32]
}

func newInputDemo(s *studio) *inputDemo {
	return &inputDemo{
		studio: s, name: yui.NewValue("Studio sample"), result: yui.NewValue(""),
		checked: yui.NewValue(true), choice: yui.NewValue("balanced"),
		format: yui.NewValue(0), level: yui.NewValue(float32(65)),
	}
}

func (d *inputDemo) reset() {
	d.name.Set("Studio sample")
	d.checked.Set(true)
	d.choice.Set("balanced")
	d.format.Set(0)
	d.level.Set(65)
	d.result.Set("")
}

func validName(value string) string {
	if utf8.RuneCountInString(strings.TrimSpace(value)) < 3 {
		return "Enter at least three characters."
	}
	return ""
}

func (d *inputDemo) submit(value string) {
	if invalid := validName(value); invalid != "" {
		d.result.Set(invalid)
		d.studio.events.record(inputID, "input.name", "validation", invalid, "Warning")
		return
	}
	d.result.Set("Submitted: " + strings.TrimSpace(value))
	d.studio.note("input.name", "submit", "Valid name")
}

func (d *inputDemo) nameEditor() widget.Widget {
	return d.studio.field(textfield.ValueSignal(d.name), textfield.A11yLabel("Sample name"),
		textfield.MaxLength(40),
		textfield.OnChange(func(v string) {
			d.result.Set(validName(v))
			d.studio.note("input.name", "change", fmt.Sprintf("%d characters", utf8.RuneCountInString(v)))
		}), textfield.OnSubmit(d.submit))
}

func (d *inputDemo) levelEditor() widget.Widget {
	return slider.New(slider.Min(0), slider.Max(100), slider.Step(1), slider.ValueSignal(d.level),
		slider.A11yHint("Sample intensity, from 0 to 100"),
		slider.PainterOpt(material3.SliderPainter{Theme: d.studio.widgetTheme}),
		slider.OnChange(func(v float32) { d.studio.note("input.level", "change", fmt.Sprintf("%.0f", v)) }))
}

func (d *inputDemo) preview() widget.Widget {
	s := d.studio
	action := func(name string, variant button.Variant) widget.Widget {
		return s.action(name, func() {
			d.result.Set(name + " activated.")
			s.note("input.button."+strings.ToLower(name), "activate", name)
		}, button.VariantOpt(variant))
	}
	buttons := wrapping(
		action("Filled", button.Filled), action("Outlined", button.Outlined),
		action("Text", button.TextOnly), action("Tonal", button.Tonal),
		s.action("Disabled", func() { s.note("input.button.disabled", "activate", "") }, button.Disabled(true)),
	)
	return primitives.VBox(heading("Input controls"),
		s.card(label("Buttons"), buttons),
		s.card(label("Sample name"), d.nameEditor(),
			primitives.HBox(s.action("Submit", func() { d.submit(d.name.Get()) }, button.VariantOpt(button.Filled)),
				s.action("Clear", func() {
					d.name.Set("")
					d.result.Set("")
					s.note("input.name", "clear", "")
				})).Gap(8), bindText(primitives.TextFn(d.result.Get).FontSize(13), watch(d.result))),
		s.card(label("Selection"),
			checkbox.New(checkbox.Label("Include notes"), checkbox.CheckedSignal(d.checked),
				checkbox.PainterOpt(material3.CheckboxPainter{Theme: s.widgetTheme}),
				checkbox.OnToggle(func(v bool) { s.note("input.notes", "change", fmt.Sprint(v)) })),
			checkbox.New(checkbox.Label("Mixed selection"), checkbox.Indeterminate(true), checkbox.Disabled(true),
				checkbox.PainterOpt(material3.CheckboxPainter{Theme: s.widgetTheme})),
			radio.NewGroup(radio.Items(radio.ItemDef{Value: "balanced", Label: "Balanced"}, radio.ItemDef{Value: "precise", Label: "Precise"}),
				radio.DirectionOpt(radio.Horizontal), radio.GroupA11yLabel("Sample preset"),
				radio.GroupPainter(material3.RadioPainter{Theme: s.widgetTheme}),
				radio.SelectedSignal(d.choice), radio.OnChange(func(v string) { s.note("input.preset", "change", v) })),
			dropdown.New(dropdown.Items("PNG", "JPEG", "WebP"), dropdown.SelectedSignal(d.format),
				dropdown.PainterOpt(material3.DropdownPainter{Theme: s.widgetTheme}),
				dropdown.A11yHint("Output format"), dropdown.OnChange(func(_ int, v string) { s.note("input.format", "change", v) }))),
		s.card(bindText(primitives.TextFn(func() string { return fmt.Sprintf("Intensity · %.0f%%", d.level.Get()) }).Bold(), watch(d.level)),
			d.levelEditor()),
	).Padding(22).Gap(14).CrossAlign(primitives.CrossAxisStretch)
}

func (d *inputDemo) inspector() widget.Widget {
	return primitives.VBox(label("Text · 3–40 characters"), d.nameEditor(),
		label("Intensity · 0–100"), d.levelEditor(), label("Submit status · read-only"),
		bindText(primitives.TextFn(d.result.Get).FontSize(13), watch(d.result))).Gap(10).CrossAlign(primitives.CrossAxisStretch)
}

func wrapping(children ...widget.Widget) widget.Widget {
	style := layout.DefaultStyle()
	style.FlexWrap, style.Gap = layout.FlexWrapOn, 8
	return yui.Arrange(&layout.FlexLayout{}, style, children...)
}
