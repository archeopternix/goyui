package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	yui "github.com/archeopternix/goyui"
)

type inputDemo struct {
	studio              *studio
	name, result, notes yui.Value[string]
	checked             yui.Value[bool]
	choice              yui.Value[string]
	format              yui.Value[int]
	level               yui.Value[float32]
}

func newInputDemo(s *studio) *inputDemo {
	return &inputDemo{studio: s, name: yui.NewValue("Studio sample"), result: yui.NewValue(""),
		notes: yui.NewValue("First line\nSecond line"), checked: yui.NewValue(true),
		choice: yui.NewValue("balanced"), format: yui.NewValue(0), level: yui.NewValue(float32(65))}
}

func (d *inputDemo) reset() {
	d.name.Set("Studio sample")
	d.checked.Set(true)
	d.choice.Set("balanced")
	d.format.Set(0)
	d.level.Set(65)
	d.result.Set("")
	d.notes.Set("First line\nSecond line")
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
func (d *inputDemo) nameEditor() yui.Component {
	return yui.TextField("Sample name").HideLabel().Bind(d.name).MaxLength(40).Validate(validName).
		OnChange(func(v string) {
			d.result.Set(validName(v))
			d.studio.note("input.name", "change", fmt.Sprintf("%d characters", utf8.RuneCountInString(v)))
		}).
		OnSubmit(d.submit)
}
func (d *inputDemo) levelEditor() yui.Component {
	return yui.Slider("Sample intensity, from 0 to 100", 0, 100, 1, d.level, func(v float32) {
		d.studio.note("input.level", "change", fmt.Sprintf("%.0f", v))
	})
}
func (d *inputDemo) preview() yui.Component {
	s := d.studio
	variant := func(name string) *yui.ButtonBuilder {
		return action(name, func() {
			d.result.Set(name + " activated.")
			s.note("input.button."+strings.ToLower(name), "activate", name)
		})
	}
	buttons := wrapping(yui.Button("Neutral").Small().OnClick(func() { d.result.Set("Neutral activated.") }),
		variant("Filled").Primary(), variant("Outlined"), variant("Text").TextOnly(),
		variant("Tonal").Tonal(), variant("Destructive").Destructive(),
		action("Disabled", func() { s.note("input.button.disabled", "activate", "") }).Disabled(true))
	changeAppearance := func(int, string) { s.applyTheme() }
	appearance := card(label("Appearance"), wrapping(
		frame(150, 0, yui.Column().Gap(4).Children(yui.Label("Color mode"), yui.DropdownWith("", "Color mode", modeNames, s.modeIndex, changeAppearance))),
		frame(150, 0, yui.Column().Gap(4).Children(yui.Label("Density"), yui.DropdownWith("", "Density", densityNames, s.densityIndex, changeAppearance))),
		frame(175, 0, yui.Column().Gap(4).Children(yui.Label("Accent"), yui.DropdownWith("", "Accent", accentNames, s.accentIndex, changeAppearance))),
	))
	return yui.Column().Padding(22).Gap(14).Children(heading("Input controls"), appearance, card(label("Buttons"), buttons,
		wrapping(yui.Button("Änderungen für dieses Projekt speichern").Primary().OnClick(func() { d.result.Set("Änderungen gespeichert.") }),
			yui.Button("Save changes for this project").Secondary().OnClick(func() { d.result.Set("Changes saved.") }))),
		card(label("Sample name"), d.nameEditor(), yui.Row().Gap(8).Children(action("Submit", func() { d.submit(d.name.Get()) }).Primary(),
			action("Clear", func() { d.name.Set(""); d.result.Set(""); s.note("input.name", "clear", "") })), yui.BoundLabel(d.result)),
		card(yui.TextArea("Notes", d.notes)),
		card(yui.ReadOnlyTextArea("Notes preview (read-only)", d.notes.AsReadonly())),
		card(label("Selection"),
			yui.CheckboxWith("Include notes", d.checked, yui.CheckboxOptions{OnChange: func(v bool) { s.note("input.notes", "change", fmt.Sprint(v)) }}),
			yui.CheckboxWith("Mixed selection", nil, yui.CheckboxOptions{Indeterminate: true, Disabled: true}),
			yui.Radio("Sample preset", []yui.RadioOption{{ID: "balanced", Label: "Balanced"}, {ID: "precise", Label: "Precise"}}, d.choice,
				func(v string) { s.note("input.preset", "change", v) }),
			yui.DropdownWith("", "Output format", []string{"PNG", "JPEG", "WebP"}, d.format, func(_ int, v string) { s.note("input.format", "change", v) })),
		card(yui.TextFunc(func() string { return fmt.Sprintf("Intensity · %.0f%%", d.level.Get()) }, yui.Observe(d.level)).Bold(), d.levelEditor()))
}
func (d *inputDemo) inspector() yui.Component {
	return yui.Column().Gap(10).Children(label("Text · 3–40 characters"), d.nameEditor(),
		label("Intensity · 0–100"), d.levelEditor(), label("Submit status · read-only"), yui.BoundLabel(d.result))
}
