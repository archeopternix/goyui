package main

import yui "github.com/archeopternix/goyui"

type navigationDemo struct {
	studio           *studio
	selected, detail yui.Value[string]
	tab              yui.Value[int]
	ratio            yui.Value[float32]
	expanded         yui.Value[bool]
	docking          *yui.Region
	docked, right    bool
}

func newNavigationDemo(s *studio) *navigationDemo {
	return &navigationDemo{studio: s, selected: yui.NewValue("home"), detail: yui.NewValue("Home selected."),
		tab: yui.NewValue(0), ratio: yui.NewValue(float32(0.52)), expanded: yui.NewValue(true)}
}
func (d *navigationDemo) note(action, message string) {
	d.detail.Set(message)
	d.studio.note("navigation.demo", action, message)
}
func (d *navigationDemo) dockView() yui.Component {
	center := card(label("Workspace"), yui.Text("Dock or undock the tools panel."))
	if !d.docked {
		return center
	}
	return yui.Dock(center, card(yui.Text("Tool panel")), "Tools", d.right)
}
func (d *navigationDemo) reset() {
	d.selected.Set("home")
	d.detail.Set("Home selected.")
	d.tab.Set(0)
	d.ratio.Set(.52)
	d.expanded.Set(true)
	d.docked = false
	d.right = false
	d.studio.replace(d.docking, d.dockView())
}
func (d *navigationDemo) preview() yui.Component {
	d.docking = yui.NewRegion(d.dockView())
	commands := yui.MenuBar(yui.MenuItem{Label: "Commands", Children: []yui.MenuItem{
		{Label: "Home", Action: func() { d.note("menu", "Home command") }},
		{Label: "Tools", Action: func() { d.note("menu", "Tools command") }},
	}})
	side := yui.Stripe([]yui.RadioOption{{ID: "home", Label: "Home"}, {ID: "tools", Label: "Tools"}}, d.selected,
		func(id string) { d.note("stripe", id+" selected.") })
	tabs := yui.Tabs([]yui.Tab{
		{Label: "Overview", Content: card(yui.Text("Switch tabs or resize the split."))},
		{Label: "Details", Content: card(yui.Text("The details tab has its own content."))},
	}, d.tab, func(n int) { d.note("tab", []string{"Overview selected.", "Details selected."}[n]) })
	dock := func(right bool) {
		d.docked = true
		d.right = right
		d.studio.replace(d.docking, d.dockView())
		if right {
			d.note("dock", "Docked right.")
		} else {
			d.note("dock", "Docked left.")
		}
	}
	details := yui.Box(yui.BoxStyle{PaddingY: 6, Align: yui.Stretch}, card(yui.Text("Collapsible details.")))
	collapsible := yui.Collapsible("Details", d.expanded, details, func(open bool) {
		if open {
			d.note("expand", "Section expanded.")
		} else {
			d.note("collapse", "Section collapsed.")
		}
	})
	detailsPane := yui.Box(yui.BoxStyle{PaddingX: 6, Align: yui.Stretch}, collapsible)
	return yui.Column().Padding(22).Gap(12).Children(heading("Navigation"),
		card(commands, yui.Toolbar(44, yui.ToolAction{Label: "Run command", Action: func() { d.note("toolbar", "Toolbar command") }}),
			frame(0, 230, yui.Row().Children(side, yui.Expanded(yui.Split(tabs, detailsPane, 180, 160, d.ratio))))),
		card(label("Docking"), yui.Row().Gap(8).Children(action("Dock left", func() { dock(false) }), action("Dock right", func() { dock(true) }),
			action("Undock", func() {
				d.docked = false
				d.studio.replace(d.docking, d.dockView())
				d.note("undock", "Panel undocked.")
			})), frame(0, 210, d.docking)),
		yui.BoundLabel(d.detail))
}
