package showcase

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	yui "github.com/archeopternix/goyui"
)

type settingsDemo struct {
	studio                       *studio
	name, output, notes, message yui.Value[string]
	format, step                 yui.Value[int]
	quality                      yui.Value[float32]
	notify                       yui.Value[bool]
	region                       *yui.Region
}

func newSettingsDemo(s *studio) *settingsDemo {
	return &settingsDemo{studio: s, name: yui.NewValue(""), output: yui.NewValue(""), notes: yui.NewValue(""),
		message: yui.NewValue(""), format: yui.NewValue(0), step: yui.NewValue(0), quality: yui.NewValue(float32(75)), notify: yui.NewValue(true)}
}
func (d *settingsDemo) reset() {
	d.name.Set("")
	d.output.Set("")
	d.notes.Set("")
	d.message.Set("")
	d.format.Set(0)
	d.step.Set(0)
	d.quality.Set(75)
	d.notify.Set(true)
	if d.region != nil {
		d.studio.replace(d.region, d.wizard())
	}
}
func (d *settingsDemo) validName() error {
	if utf8.RuneCountInString(strings.TrimSpace(d.name.Get())) < 3 {
		return errors.New("Enter a project name with at least three characters.")
	}
	return nil
}
func (d *settingsDemo) validOutput() error {
	if strings.TrimSpace(d.output.Get()) == "" {
		return errors.New("Enter an output path.")
	}
	return nil
}
func (d *settingsDemo) apply() {
	if err := d.validName(); err != nil {
		d.message.Set(err.Error())
		return
	}
	if err := d.validOutput(); err != nil {
		d.message.Set(err.Error())
		return
	}
	d.message.Set("Settings applied for " + strings.TrimSpace(d.name.Get()) + ".")
	d.studio.note("settings", "apply", "Sample settings applied")
}
func (d *settingsDemo) wizard() yui.Component {
	return yui.Wizard(d.step, []yui.WizardStep{
		{Title: "Project", Content: yui.TextField("Project name").Bind(d.name), Validate: d.validName},
		{Title: "Output", Content: yui.TextField("Output path").Bind(d.output), Validate: d.validOutput},
		{Title: "Review", Content: yui.TextFunc(func() string { return "Project " + d.name.Get() + " · " + d.output.Get() }, yui.Observe(d.name), yui.Observe(d.output))},
	}, func(step int) { d.studio.note("settings.wizard", "step", fmt.Sprint(step+1)) }, func() { d.apply(); d.studio.note("settings.wizard", "finish", "") }, func() {
		d.message.Set("Wizard cancelled.")
		d.studio.note("settings.wizard", "cancel", "")
	})
}
func (d *settingsDemo) preview() yui.Component {
	d.region = yui.NewRegion(d.wizard())
	return yui.Column().Padding(22).Gap(12).Children(heading("Forms and settings"),
		yui.SettingsPanel(yui.Column().Gap(8).Children(yui.Grid(2).Gap(8).Children(yui.TextField("Project name").Bind(d.name),
			yui.TextField("Output path").Bind(d.output)),
			yui.Grid(2).Gap(8).Children(yui.DropdownWith("Format", "Output format", []string{"PNG", "JPEG", "WebP"}, d.format, nil),
				yui.Checkbox("Notifications", d.notify)),
			label("Quality"), yui.Slider("Quality", 0, 100, 1, d.quality, nil),
			yui.TextArea("Notes", d.notes)),
			d.apply, d.reset), yui.BoundLabel(d.message), d.region)
}
