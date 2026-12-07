package main

import (
	"fmt"
	"strings"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/widgetspec"
)

type registryDemo struct {
	studio               *studio
	specs, filtered      []widgetspec.Spec
	query, selectedID    yui.Value[string]
	count, selected, tab yui.Value[int]
	tree                 yui.Value[yui.TreeNode]
	details              *yui.Region
}

func newRegistryDemo(s *studio, specs []widgetspec.Spec) *registryDemo {
	d := &registryDemo{studio: s, specs: specs, query: yui.NewValue(""), selectedID: yui.NewValue(""), count: yui.NewValue(0),
		selected: yui.NewValue(-1), tab: yui.NewValue(0), tree: yui.NewValue(yui.TreeNode{})}
	d.refresh()
	return d
}

func (d *registryDemo) refresh() {
	query := strings.ToLower(strings.TrimSpace(d.query.Get()))
	d.filtered = d.filtered[:0]
	root := yui.TreeNode{ID: "registry", Label: "Registered widgets", Expanded: true}
	categories := make(map[string]int)
	index := 0
	for _, spec := range d.specs {
		if !strings.Contains(strings.ToLower(spec.ID+" "+spec.Name+" "+spec.Category), query) {
			continue
		}
		if spec.ID == d.selectedID.Get() {
			index = len(d.filtered)
		}
		d.filtered = append(d.filtered, spec)
		group, exists := categories[spec.Category]
		if !exists {
			group = len(root.Children)
			categories[spec.Category] = group
			root.Children = append(root.Children, yui.TreeNode{ID: "category:" + spec.Category, Label: spec.Category, Expanded: true})
		}
		g := &root.Children[group]
		g.Children = append(g.Children, yui.TreeNode{ID: spec.ID, Label: spec.Name})
	}
	d.tree.Set(root)
	d.count.Set(len(d.filtered))
	d.selectRow(index)
}

func (d *registryDemo) selectRow(index int) {
	if index < 0 || index >= len(d.filtered) {
		d.selected.Set(-1)
		d.selectedID.Set("")
		d.studio.replace(d.details, registryDetails(yui.Text("No matching descriptions.")))
		return
	}
	d.selected.Set(index)
	spec := d.filtered[index]
	d.selectedID.Set(spec.ID)
	d.studio.replace(d.details, registryDetails(yui.MarkdownViewer(spec.Markdown())))
}

func registryDetails(content yui.Component) yui.Component {
	padded := yui.Box(yui.BoxStyle{PaddingX: 12, PaddingY: 8, Align: yui.Stretch}, content)
	return yui.ScrollContent(padded, false, nil)
}

func (d *registryDemo) reset() {
	d.query.Set("")
	d.selectedID.Set("")
	d.tab.Set(0)
	d.refresh()
	d.studio.mountPage()
}

func (d *registryDemo) preview() yui.Component {
	d.details = yui.NewRegion(nil)
	d.selectRow(d.selected.Get())
	table := yui.DataTable("Registered descriptors", []yui.TableColumn{{ID: "name", Title: "Widget", Width: 140}, {ID: "category", Title: "Category", Width: 112}},
		d.count, d.selected, func(index int, column string) string {
			if index < 0 || index >= len(d.filtered) {
				return ""
			}
			spec := d.filtered[index]
			if column == "category" {
				return spec.Category
			}
			return spec.Name
		}, func(index int) { d.selectRow(index); d.studio.note("registry.widget", "select", d.selectedID.Get()) }, nil)
	tree := yui.Tree("Descriptor categories", d.tree, d.selectedID, func(id string) {
		for i, spec := range d.filtered {
			if spec.ID == id {
				d.selectRow(i)
				d.studio.note("registry.widget", "select", id)
				return
			}
		}
	})
	browser := d.studio.previewTabs([]yui.Tab{{Label: "Table", Content: table}, {Label: "Categories", Content: tree}}, d.tab, nil)
	return yui.Column().Padding(22).Gap(12).Children(heading("Widget registry"),
		d.studio.app.SearchBox(d.studio.ctx, "Search descriptors", d.query, refreshInterval, func(string) { d.refresh() }),
		yui.TextFunc(func() string { return fmt.Sprintf("%d registered descriptors match", d.count.Get()) }, yui.Observe(d.count)),
		frame(0, 440, yui.Split(browser, yui.Outline(d.details), 215, 210, yui.NewValue(float32(.39)))))
}
