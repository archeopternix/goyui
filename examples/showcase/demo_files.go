package main

import (
	"path/filepath"
	"strings"

	yui "github.com/archeopternix/goyui"
)

type fileDemo struct {
	studio          *studio
	input, output   yui.Value[string]
	query           yui.Value[string]
	items           yui.Value[[]string]
	count           yui.Value[int]
	tree            yui.Value[yui.TreeNode]
	selected        yui.Value[int]
	treeSelected    yui.Value[string]
	details         *yui.Region
	file, directory *yui.PathPicker
	dispose         func()
}

func newFileDemo(s *studio) *fileDemo {
	d := &fileDemo{studio: s, input: yui.NewValue(""), output: yui.NewValue(""),
		query: yui.NewValue(""), items: yui.NewValue[[]string](nil), count: yui.NewValue(0), tree: yui.NewValue(yui.TreeNode{}), selected: yui.NewValue(-1), treeSelected: yui.NewValue("")}
	d.filter()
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

func (d *fileDemo) reset() { d.input.Set(""); d.output.Set(""); d.query.Set(""); d.filter() }

func (d *fileDemo) filter() {
	query := strings.ToLower(strings.TrimSpace(d.query.Get()))
	var visible []string
	root := yui.TreeNode{ID: "fixtures", Label: "Embedded fixtures", Expanded: true}
	for _, name := range []string{"overview.png", "demo_files.go", "demo_data.go", "demo_settings.go"} {
		if strings.Contains(name, query) {
			visible = append(visible, name)
			root.Children = append(root.Children, yui.TreeNode{ID: name, Label: name})
		}
	}
	d.items.Set(visible)
	d.tree.Set(root)
	d.count.Set(len(visible))
	d.selectFile(-1)
}

func (d *fileDemo) selectFile(index int) {
	d.selected.Set(index)
	files := d.items.Get()
	if index < 0 || index >= len(files) {
		d.treeSelected.Set("")
		d.studio.replace(d.details, yui.Text("Select an embedded sample to preview it."))
		return
	}
	name := files[index]
	d.treeSelected.Set(name)
	var preview yui.Component
	switch name {
	case "overview.png":
		preview = yui.Image(d.studio.artwork, "GoYUI Studio sample artwork", 240, 130, 6)
	default:
		content, err := sources.ReadFile(name)
		if err != nil {
			preview = yui.Text(err.Error())
		} else {
			var lines []yui.Component
			parts := strings.SplitN(string(content), "\n", 7)
			for _, line := range parts[:min(6, len(parts))] {
				lines = append(lines, yui.Text(strings.ReplaceAll(line, "\t", "    ")).Monospace().Size(12))
			}
			preview = yui.Column().Children(lines...)
		}
	}
	d.studio.replace(d.details, card(label(name), preview))
	d.studio.note("files.fixture", "select", name)
}

func (d *fileDemo) preview() yui.Component {
	path := func(value yui.Value[string], empty string) yui.Component {
		return yui.TextFunc(func() string {
			if selected := value.Get(); selected != "" {
				return selected
			}
			return empty
		}, yui.Observe(value))
	}
	d.details = yui.NewRegion(yui.Text("Select an embedded sample to preview it."))
	selected := d.selected.Get()
	if selected >= 0 {
		d.selectFile(selected)
	}
	table := yui.DataTable("Embedded samples", []yui.TableColumn{{ID: "name", Title: "Filename", Width: 175}, {ID: "type", Title: "Type", Width: 80}}, d.count, d.selected,
		func(index int, column string) string {
			files := d.items.Get()
			if index < 0 || index >= len(files) {
				return ""
			}
			if column == "type" {
				return filepath.Ext(files[index])
			}
			return files[index]
		}, d.selectFile, nil)
	fixtures := d.studio.previewTabs([]yui.Tab{
		{Label: "List", Content: insetList(yui.List(d.items, d.selected, 30, d.selectFile))},
		{Label: "Tree", Content: yui.Tree("Embedded samples", d.tree, d.treeSelected, func(id string) {
			for i, name := range d.items.Get() {
				if name == id {
					d.selectFile(i)
					return
				}
			}
		})},
		{Label: "Table", Content: table},
	}, yui.NewValue(0), nil)
	return yui.Column().Gap(14).Padding(22).Children(heading("File explorer"),
		card(d.studio.app.SearchBox(d.studio.ctx, "Search embedded samples", d.query, refreshInterval, func(string) { d.filter() }),
			frame(0, 200, fixtures), d.details),
		card(label("Input file"),
			yui.Text("Select a text or Markdown file, or drop it anywhere in this window while this page is active."),
			d.file.Button().Secondary().Small(), path(d.input, "No file selected")),
		card(label("Output directory"), d.directory.Button().Secondary().Small(), path(d.output, "No directory selected")))
}
