package main

import (
	"context"
	"fmt"
	"image"
	"strings"

	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/core/toolbar"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/icon"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/theme/cupertino"
	"github.com/gogpu/ui/theme/devtools"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

const (
	overviewID = "overview"
	inputID    = "input"
	layoutID   = "layout"
	jobsID     = "jobs"
)

type demo struct {
	id, title, source string
	widgets           []string
	preview           func() widget.Widget
	inspector         func() widget.Widget
	reset             func()
}

type studio struct {
	ctx                 context.Context
	app                 *yui.App
	artwork             image.Image
	registry            map[string]widgetSpec
	demos               []demo
	page, search        yui.Value[string]
	navSelection        yui.Value[string]
	message             yui.Value[string]
	tab, themeIndex     yui.Value[int]
	leftRatio, ratio    yui.Value[float32]
	dark, narrow        bool
	closeRequested      bool
	palette             *theme.Theme
	widgetTheme         *material3.Theme
	buttonPainter       button.Painter
	fieldPainter        textfield.Painter
	preview, inspector  *yui.Pane
	source, docs        *yui.Pane
	monitor, layoutView *yui.Pane
	catalogTiles        *yui.Pane
	navRoot             yui.Value[*treeview.TreeNode]
	searchField         *textfield.Widget
	events              *eventMonitor
	input               *inputDemo
	layout              *layoutDemo
	jobs                *jobDemo
	category            string
}

func newStudio(ctx context.Context) (*studio, error) {
	art, err := decodeArtwork()
	if err != nil {
		return nil, err
	}
	s := &studio{
		ctx: ctx, artwork: art, registry: phaseARegistry(),
		page: yui.NewValue(overviewID), search: yui.NewValue(""),
		navSelection: yui.NewValue(overviewID),
		message:      yui.NewValue(""), tab: yui.NewValue(0), themeIndex: yui.NewValue(0),
		leftRatio: yui.NewValue(float32(0.18)), ratio: yui.NewValue(float32(0.72)),
		navRoot: yui.NewValue[*treeview.TreeNode](nil),
	}
	s.setPalette()
	s.app = yui.NewApp("GoYUI Studio", 1440, 900, 900, 650, s.palette)
	s.events = newEventMonitor(s)
	s.input = newInputDemo(s)
	s.layout = newLayoutDemo(s)
	s.jobs, err = newJobDemo(s)
	if err != nil {
		return nil, err
	}
	s.demos = []demo{
		{overviewID, "Overview", "catalog.go", []string{"Box", "Text", "Image", "Grid", "Badge", "Chip"}, s.overview, nil,
			func() { s.category = ""; s.preview.Replace(scroll(s.overview())) }},
		{inputID, "Input controls", "demo_input.go", []string{"Button", "Checkbox", "Radio", "TextField", "Dropdown", "Slider"},
			s.input.preview, s.input.inspector, s.input.reset},
		{layoutID, "Layout playground", "demo_layout.go", []string{"HBox", "VBox", "Grid", "Flexbox", "Stack", "Expanded", "Box", "ScrollView"},
			s.layout.preview, s.layout.inspector, s.layout.reset},
		{jobsID, "Background jobs", "demo_jobs.go", []string{"Button", "ProgressBar", "Progress", "ScrollView", "LogPreview", "LogViewer", "JobActions", "JobProgress"},
			s.jobs.preview, s.jobs.inspector, s.jobs.reset},
	}
	s.app.OnCloseRequest(func() bool {
		if !s.jobs.busy.Get() {
			return true
		}
		s.jobs.cancelRun()
		s.closeRequested = true
		s.message.Set("The job is cancelling. Close Studio again after it stops.")
		s.events.record(jobsID, "job.close", "veto", "Waiting for cancellation", "Warning")
		return false
	})
	s.app.OnResize(func(w, _ int) {
		narrow := w < 1050
		if narrow == s.narrow {
			return
		}
		s.narrow = narrow
		if !narrow && s.tab.Get() == 5 {
			s.tab.Set(0)
		}
		s.rebuild()
	})
	return s, nil
}

func (s *studio) setPalette() {
	accent := widget.Hex(0x087F83)
	switch s.themeIndex.Get() {
	case 1:
		m := material3.New(accent)
		if s.dark {
			m = material3.NewDark(accent)
		}
		s.palette, s.buttonPainter, s.fieldPainter = m.AsTheme(), material3.ButtonPainter{Theme: m}, material3.TextFieldPainter{Theme: m}
	case 2:
		c := cupertino.NewTheme()
		p := theme.DefaultLight()
		if s.dark {
			c, p = cupertino.NewDarkTheme(), theme.DefaultDark()
		}
		p.Name = "Cupertino"
		p.Colors.Background, p.Colors.Surface = c.Colors.SystemBackground, c.Colors.SecondarySystemBackground
		p.Colors.OnSurface, p.Colors.OnBackground = c.Colors.Label, c.Colors.Label
		p.Colors.Primary, p.Colors.OnPrimary = c.Colors.Accent, c.Colors.OnAccent
		p.Colors.Divider, p.Colors.Outline = c.Colors.Separator, c.Colors.OpaqueSeparator
		s.palette, s.buttonPainter, s.fieldPainter = p, cupertino.ButtonPainter{Theme: c}, cupertino.TextFieldPainter{Theme: c}
	case 3:
		d := devtools.NewTheme()
		if s.dark {
			d = devtools.NewDarkTheme()
		}
		s.palette, s.buttonPainter, s.fieldPainter = d.AsTheme(), devtools.ButtonPainter{Theme: d}, devtools.TextFieldPainter{Theme: d}
	default:
		f := fluent.NewTheme(fluent.WithAccentColor(accent))
		if s.dark {
			f = fluent.NewDarkTheme(fluent.WithAccentColor(accent))
		}
		s.palette, s.buttonPainter, s.fieldPainter = f.AsTheme(), fluent.ButtonPainter{Theme: f}, fluent.TextFieldPainter{Theme: f}
	}
	m := material3.New(s.palette.Colors.Primary)
	if s.dark {
		m = material3.NewDark(s.palette.Colors.Primary)
	}
	c := s.palette.Colors
	m.Colors.Primary, m.Colors.OnPrimary = c.Primary, c.OnPrimary
	m.Colors.Background, m.Colors.OnBackground = c.Background, c.OnBackground
	m.Colors.Surface, m.Colors.OnSurface = c.Surface, c.OnSurface
	m.Colors.SurfaceContainer, m.Colors.SurfaceContainerLow = c.Surface, c.Surface
	m.Colors.SurfaceVariant, m.Colors.OnSurfaceVariant = c.SurfaceVariant, c.OnSurface
	m.Colors.Outline, m.Colors.OutlineVariant = c.Outline, c.Divider
	s.widgetTheme = m
}

func (s *studio) applyTheme() {
	s.setPalette()
	s.app.SetTheme(s.palette)
	s.rebuild()
	s.note("shell.theme", "change", s.palette.Name)
}

func (s *studio) rebuild() {
	s.preview, s.inspector, s.source, s.docs, s.monitor = yui.Slot(nil), yui.Slot(nil), yui.Slot(nil), yui.Slot(nil), yui.Slot(nil)
	s.navRoot.Set(s.navigation())
	s.searchField = s.field(textfield.ValueSignal(s.search), textfield.Placeholder("Search demos or widgets"),
		textfield.A11yLabel("Search catalog"), textfield.OnChange(func(string) {
			s.navRoot.Set(s.navigation())
			if s.page.Get() == overviewID {
				s.catalogTiles.Replace(s.catalogGrid())
			}
		}))
	menuBar := menu.NewBar([]menu.TopMenu{
		menu.BarMenu("File", menu.Item("Reset demo", "", s.reset), menu.Item("Exit", "", s.app.Close)),
		menu.BarMenu("View", menu.SubMenu("Theme",
			menu.Item("Fluent", "", func() { s.selectTheme(0) }),
			menu.Item("Material", "", func() { s.selectTheme(1) }),
			menu.Item("Cupertino", "", func() { s.selectTheme(2) }),
			menu.Item("DevTools", "", func() { s.selectTheme(3) })),
			menu.Item("Toggle light / dark", "", s.toggleDark), menu.Item("Toggle event monitor", "", s.toggleMonitor)),
		menu.BarMenu("Widgets", menu.Item("Search", "", func() { s.app.Context().RequestFocus(s.searchField) }),
			menu.Item("Catalog", "", func() { s.open(overviewID); s.selectTab(0) })),
		menu.BarMenu("Help", menu.Item("About Studio", "", func() {
			dialog.New(dialog.Title("GoYUI Studio · Phase A"), dialog.MaxWidth(420),
				dialog.PainterOpt(material3.DialogPainter{Theme: s.widgetTheme}),
				dialog.Actions(dialog.Action{Label: "Close", Default: true})).Show(s.app.Context())
		}), menu.Item("Documentation", "", func() { s.selectTab(4) })),
	}, menu.PainterOpt(material3.MenuPainter{Theme: s.widgetTheme}))
	painter := toolbar.PainterOpt(material3.ToolbarPainter{Theme: s.widgetTheme})
	controls := primitives.HBox(
		primitives.Box(toolbar.New(toolbar.Height(49), painter,
			toolbar.Items(toolbar.TextIconButton("Reset demo", icon.Refresh, s.reset)))).Width(100),
		primitives.Box(s.searchField).Width(220),
		primitives.Expanded(primitives.Box()),
		primitives.Box(dropdown.New(dropdown.Items("Fluent", "Material", "Cupertino", "DevTools"),
			dropdown.SelectedSignal(s.themeIndex), dropdown.A11yHint("Design system"),
			dropdown.PainterOpt(material3.DropdownPainter{Theme: s.widgetTheme}),
			dropdown.OnChange(func(int, string) { s.applyTheme() }))).Width(130),
		primitives.Box(toolbar.New(toolbar.Height(49), painter, toolbar.Items(
			toolbar.TextIconButton("Light / dark", icon.Settings, s.toggleDark),
			toolbar.TextIconButton("Events", icon.Terminal, s.toggleMonitor)))).Width(195),
	).Gap(6).CrossAlign(primitives.CrossAxisCenter).Background(s.palette.Colors.Surface)
	// Navigation has its own selection signal so selecting the tree's branch
	// cannot replace the active demo ID.
	nav := treeview.New(treeview.RootSignal(s.navRoot), treeview.SelectedNodeSignal(s.navSelection),
		treeview.A11yLabel("Showcase pages"), treeview.ItemHeight(32), treeview.SelectionModeOpt(treeview.SelectionSingle),
		treeview.PainterOpt(material3.TreeViewPainter{Theme: s.widgetTheme}),
		treeview.OnSelect(func(node *treeview.TreeNode) { s.open(node.ID) }))
	tabs := []tabview.Tab{
		{Label: "Preview", Content: s.preview}, {Label: "Go", Content: s.source},
		{Label: "YAML", Disabled: true}, {Label: "JSON", Disabled: true},
		{Label: "Documentation", Content: s.docs},
	}
	if s.narrow {
		tabs = append(tabs, tabview.Tab{Label: "Inspector", Content: s.inspector})
	}
	var center widget.Widget = tabview.New(tabs, tabview.SelectedSignalOpt(s.tab),
		tabview.PainterOpt(material3.TabViewPainter{Theme: s.widgetTheme}),
		tabview.OnSelect(s.selectTab))
	if !s.narrow {
		center = newStudioSplit(splitview.First(center), splitview.Second(s.inspector),
			splitview.MinFirst(375), splitview.MinSecond(246), splitview.RatioSignal(s.ratio),
			splitview.PainterOpt(material3.SplitViewPainter{Theme: s.widgetTheme}))
	}
	body := newStudioSplit(splitview.First(nav), splitview.Second(center), splitview.MinFirst(150),
		splitview.MinSecond(620), splitview.RatioSignal(s.leftRatio),
		splitview.PainterOpt(material3.SplitViewPainter{Theme: s.widgetTheme}))
	if s.events.visible {
		s.monitor.Replace(s.events.panel())
	}
	status := primitives.HBox(
		bindText(primitives.TextFn(func() string { return s.active().title + "  ·  Job " + s.jobs.status.Get() }).FontSize(12),
			watch(s.page), watch(s.jobs.status)),
		primitives.Expanded(bindText(primitives.TextFn(s.message.Get).FontSize(12), watch(s.message))),
		bindText(primitives.TextFn(func() string { return fmt.Sprintf("%d events", s.events.count.Get()) }).FontSize(12),
			watch(s.events.count)),
	).Gap(18).PaddingXY(16, 8).Background(s.palette.Colors.Surface)
	root := primitives.VBox(menuBar, controls, primitives.Expanded(body), s.monitor, status).
		CrossAlign(primitives.CrossAxisStretch).Background(s.palette.Colors.Background)
	s.mountPage()
	s.selectTab(s.tab.Get())
	s.app.SetRoot(root)
}

func (s *studio) selectTab(index int) {
	s.tab.Set(index)
	s.preview.SetVisible(index == 0)
	s.source.SetVisible(index == 1)
	s.docs.SetVisible(index == 4)
	s.inspector.SetVisible(!s.narrow || index == 5)
	s.app.Context().Invalidate()
}

func (s *studio) selectTheme(index int) { s.themeIndex.Set(index); s.applyTheme() }
func (s *studio) toggleDark()           { s.dark = !s.dark; s.applyTheme() }

func (s *studio) mountPage() {
	d := s.active()
	s.catalogTiles, s.layoutView, s.jobs.indicator, s.jobs.logPane = nil, nil, nil, nil
	s.preview.Replace(scroll(d.preview()))
	pane := widget.Widget(primitives.Text("Select a demo with editable properties."))
	if d.inspector != nil {
		pane = d.inspector()
	}
	s.inspector.Replace(scroll(primitives.VBox(heading("Inspector"), pane).Gap(16).Padding(18).
		CrossAlign(primitives.CrossAxisStretch)))
	s.source.Replace(s.sourcePane(d.source))
	s.docs.Replace(scroll(s.documentation(d)))
}

func (s *studio) navigation() *treeview.TreeNode {
	root := &treeview.TreeNode{ID: "showcase", Label: "Showcase", Expanded: true}
	query := strings.ToLower(strings.TrimSpace(s.search.Get()))
	for _, d := range s.demos {
		if strings.Contains(strings.ToLower(d.title+" "+strings.Join(d.widgets, " ")), query) {
			root.Children = append(root.Children, &treeview.TreeNode{ID: d.id, Label: d.title})
		}
	}
	if len(root.Children) == 0 {
		root.Label = "No matching demos"
	}
	return root
}

func (s *studio) active() demo {
	for _, d := range s.demos {
		if d.id == s.page.Get() {
			return d
		}
	}
	return s.demos[0]
}

func (s *studio) open(id string) {
	if id == s.page.Get() {
		return
	}
	for _, d := range s.demos {
		if d.id == id {
			if s.page.Get() == jobsID {
				s.jobs.cancelRun()
			}
			s.page.Set(id)
			s.navSelection.Set(id)
			s.selectTab(0)
			s.message.Set("")
			s.mountPage()
			s.note("shell.navigation", "select", d.title)
			return
		}
	}
}

func (s *studio) reset() {
	d := s.active()
	d.reset()
	s.note("shell.reset", "activate", d.title)
}

func (s *studio) note(id, kind, value string) {
	s.events.record(s.page.Get(), id, kind, value, "Info")
}

func (s *studio) action(label string, click func(), options ...button.Option) *button.Widget {
	base := []button.Option{button.TextOpt(label), button.OnClick(click), button.SizeOpt(button.Small),
		button.VariantOpt(button.Outlined), button.PainterOpt(s.buttonPainter)}
	return button.New(append(base, options...)...)
}

func (s *studio) field(options ...textfield.Option) *textfield.Widget {
	return textfield.New(append([]textfield.Option{textfield.PainterOpt(s.fieldPainter)}, options...)...)
}

func (s *studio) card(children ...widget.Widget) *primitives.BoxWidget {
	return primitives.VBox(children...).Gap(12).Padding(18).Rounded(8).
		CrossAlign(primitives.CrossAxisStretch).Background(s.palette.Colors.Surface).
		BorderStyle(1, s.palette.Colors.Divider)
}

func heading(text string) *primitives.TextWidget { return primitives.Text(text).FontSize(22).Bold() }
func label(text string) *primitives.TextWidget   { return primitives.Text(text).FontSize(13).Bold() }
func scroll(content widget.Widget) *scrollview.Widget {
	return scrollview.New(content, scrollview.DirectionOpt(scrollview.Vertical))
}

type studioSplit struct {
	*splitview.Widget
}

func newStudioSplit(options ...splitview.Option) *studioSplit {
	return &studioSplit{Widget: splitview.New(options...)}
}

// The pinned SplitView offers its drag recognizer over both panels. Restrict
// it to the divider so nested dividers and sliders receive their own drags.
func (s *studioSplit) GestureHitTest(pos geometry.Point) []gesture.Recognizer {
	first := s.FirstPanel().(interface{ Bounds() geometry.Rect }).Bounds()
	second := s.SecondPanel().(interface{ Bounds() geometry.Rect }).Bounds()
	if pos.X < first.Max.X || pos.X >= second.Min.X {
		return nil
	}
	return s.Widget.GestureHitTest(pos)
}

type textBinding func(widget.Widget, widget.SchedulerRef) widget.Unbinder

type boundText struct {
	*primitives.TextWidget
	bindings []textBinding
}

func watch[T any](value yui.Value[T]) textBinding {
	return func(w widget.Widget, scheduler widget.SchedulerRef) widget.Unbinder {
		return state.BindToSchedulerLayout(value, w, scheduler)
	}
}

func bindText(text *primitives.TextWidget, bindings ...textBinding) widget.Widget {
	return &boundText{TextWidget: text, bindings: bindings}
}

func (t *boundText) Mount(ctx widget.Context) {
	if scheduler := ctx.Scheduler(); scheduler != nil {
		for _, bind := range t.bindings {
			t.AddBinding(bind(t, scheduler))
		}
	}
}
