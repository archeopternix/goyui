package main

import (
	"path/filepath"

	yui "github.com/archeopternix/goyui"
)

type fileDemo struct {
	input, output   yui.Value[string]
	file, directory *yui.PathPicker
	dispose         func()
}

func newFileDemo(s *studio) *fileDemo {
	d := &fileDemo{input: yui.NewValue(""), output: yui.NewValue("")}
	d.file = yui.FilePicker(s.app, "Choose file", d.input, ".txt", ".md")
	d.directory = yui.DirectoryPicker(s.app, "Choose directory", d.output)
	unregister := d.file.AcceptWindowDrops(func() bool { return s.page.Get() == filesID })
	inputChanged := d.input.SubscribeForever(func(path string) {
		if path != "" {
			s.events.record(filesID, "files.input", "select", filepath.Base(path), "Info")
		}
	})
	outputChanged := d.output.SubscribeForever(func(path string) {
		if path != "" {
			s.events.record(filesID, "files.output", "select", filepath.Base(path), "Info")
		}
	})
	d.dispose = func() { unregister(); inputChanged(); outputChanged() }
	return d
}

func (d *fileDemo) reset() { d.input.Set(""); d.output.Set("") }

func (d *fileDemo) preview() yui.Component {
	path := func(value yui.Value[string], empty string) yui.Component {
		return yui.TextFunc(func() string {
			if selected := value.Get(); selected != "" {
				return selected
			}
			return empty
		}, yui.Observe(value))
	}
	return yui.Column().Gap(14).Padding(22).Children(heading("File selection"),
		card(label("Input file"),
			yui.Text("Select a text or Markdown file, or drop it anywhere in this window while this page is active."),
			d.file.Button().Secondary().Small(), path(d.input, "No file selected")),
		card(label("Output directory"), d.directory.Button().Secondary().Small(), path(d.output, "No directory selected")))
}
