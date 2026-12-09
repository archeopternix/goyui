package main

import (
	"context"
	"fmt"
	"image"
	"strings"
	"time"

	yui "github.com/archeopternix/goyui"
)

const (
	overviewID         = "overview"
	inputID            = "input"
	layoutID           = "layout"
	jobsID             = "jobs"
	filesID            = "files"
	dataID             = "data"
	chartsID           = "charts"
	feedbackID         = "feedback"
	navigationID       = "navigation"
	settingsID         = "settings"
	graphicsID         = "graphics"
	registryID         = "registry"
	navigationMinWidth = 216
)

type demo struct {
	id, title, source  string
	widgets            []string
	preview, inspector func() yui.Component
	reset              func()
}

type studio struct {
	ctx                                                                 context.Context
	app                                                                 *yui.App
	artwork                                                             image.Image
	catalog                                                             map[string]catalogEntry
	shellWidgets                                                        []string
	demos                                                               []demo
	page, search, navSelection, message                                 yui.Value[string]
	tab, themeIndex                                                     yui.Value[int]
	modeIndex, densityIndex, accentIndex                                yui.Value[int]
	leftRatio, ratio                                                    yui.Value[float32]
	narrow, closeRequested                                              bool
	preview, inspector, source, docs, monitor, layoutView, catalogTiles *yui.Region
	navRoot                                                             yui.Value[yui.TreeNode]
	events                                                              *eventMonitor
	input                                                               *inputDemo
	layout                                                              *layoutDemo
	jobs                                                                *jobDemo
	files                                                               *fileDemo
	charts                                                              *chartDemo
	feedback                                                            *feedbackDemo
	graphics                                                            *graphicsDemo
	category                                                            yui.Value[string]
}

var themeNames = []string{"Windows 11", "System", "Fluent", "Material", "Cupertino", "DevTools"}
var modeNames = []string{"System", "Light", "Dark"}
var densityNames = []string{"Standard", "Compact", "Comfortable"}
var accentNames = []string{"Profile or system", "Blue", "Teal", "Purple"}

func newStudio(ctx context.Context) (*studio, error) {
	art, err := decodeArtwork()
	if err != nil {
		return nil, err
	}
	var registry yui.WidgetRegistry
	if err := yui.RegisterBuiltins(&registry); err != nil {
		return nil, fmt.Errorf("register native widgets: %w", err)
	}
	s := &studio{
		ctx: ctx, app: yui.NewDesktop("GoYUI Studio", 1440, 900, 900, 650), artwork: art,
		page: yui.NewValue(overviewID), navSelection: yui.NewValue(overviewID), search: yui.NewValue(""), message: yui.NewValue(""),
		tab: yui.NewValue(0), themeIndex: yui.NewValue(0), leftRatio: yui.NewValue(float32(0.18)), ratio: yui.NewValue(float32(0.72)),
		modeIndex: yui.NewValue(0), densityIndex: yui.NewValue(0), accentIndex: yui.NewValue(0),
		navRoot: yui.NewValue(yui.TreeNode{}), category: yui.NewValue(""),
	}
	s.events = newEventMonitor(s)
	s.input = newInputDemo(s)
	s.layout = newLayoutDemo(s)
	s.jobs, err = newJobDemo(s)
	if err != nil {
		return nil, err
	}
	s.files = newFileDemo(s)
	data := newDataDemo(s)
	s.charts = newChartDemo(s)
	s.feedback = newFeedbackDemo(s)
	navigation := newNavigationDemo(s)
	settings := newSettingsDemo(s)
	s.graphics = newGraphicsDemo(s)
	browser := newRegistryDemo(s, registry.Freeze().Specs())
	s.demos = []demo{
		{overviewID, "Overview", "catalog.go", []string{"Box", "Text", "Image", "Grid", "Badge", "Chip"}, s.overview, nil, func() { s.category.Set(""); s.replace(s.preview, scroll(s.overview())) }},
		{inputID, "Input controls", "demo_input.go", []string{"Button", "Checkbox", "Radio", "TextField", "TextArea", "Dropdown", "Slider"}, s.input.preview, s.input.inspector, s.input.reset},
		{layoutID, "Layout playground", "demo_layout.go", []string{"HBox", "VBox", "Grid", "Flexbox", "Stack", "Expanded", "Box", "ScrollView"}, s.layout.preview, s.layout.inspector, s.layout.reset},
		{jobsID, "Background jobs", "demo_jobs.go", []string{"Button", "ProgressBar", "Progress", "ScrollView", "LogPreview", "LogViewer", "JobActions", "JobProgress"}, s.jobs.preview, s.jobs.inspector, s.jobs.reset},
		{filesID, "File explorer", "demo_files.go", []string{"FilePicker", "DirectoryPicker", "FileDropZone", "Image", "ListView", "TreeView", "DataTable", "SearchBox"}, s.files.preview, nil, s.files.reset},
		{dataID, "Data explorer", "demo_data.go", []string{"ListView", "GridView", "TreeView", "DataTable"}, data.preview, nil, data.reset},
		{chartsID, "Charts and progress", "demo_charts.go", []string{"LineChart", "ProgressBar", "Progress"}, s.charts.preview, nil, s.charts.reset},
		{feedbackID, "Dialogs and feedback", "demo_feedback.go", []string{"Dialog", "Popover", "Badge", "Chip", "Notification", "Toast"}, s.feedback.preview, nil, s.feedback.reset},
		{navigationID, "Navigation", "demo_navigation.go", []string{"TabView", "SplitView", "Collapsible", "Docking", "Toolbar", "Menu", "Stripe"}, navigation.preview, nil, navigation.reset},
		{settingsID, "Forms and settings", "demo_settings.go", []string{"Grid", "TextField", "Dropdown", "Checkbox", "Radio", "Button", "TextArea", "SettingsPanel", "Wizard"}, settings.preview, nil, settings.reset},
		{graphicsID, "Graphics and rendering", "demo_graphics.go", []string{"GPUView", "RepaintBoundary", "Stack"}, s.graphics.preview, nil, s.graphics.reset},
		{registryID, "Widget registry", "demo_registry.go", []string{"DataTable", "TreeView", "TabView", "SearchBox", "MarkdownViewer"}, browser.preview, nil, browser.reset},
	}
	s.catalog, s.shellWidgets, err = studioCatalog(registry.Freeze(), s.demos)
	if err != nil {
		s.files.dispose()
		s.jobs.dispose()
		return nil, err
	}
	s.app.OnCloseRequest(func() bool {
		if s.jobs.job.CloseGuard() {
			return true
		}
		s.closeRequested = true
		s.message.Set("The job is cancelling. Close Studio again after it stops.")
		s.events.record(jobsID, "job.close", "veto", "Waiting for cancellation", "Warning")
		return false
	})
	s.app.OnResize(func(w, _ int) {
		narrow := w < 1050
		if narrow && w > navigationMinWidth {
			// The pinned splitter applies its minimums while dragging.
			s.leftRatio.Set(max(s.leftRatio.Get(), float32(navigationMinWidth)/float32(w)))
		}
		if narrow == s.narrow {
			return
		}
		s.narrow = narrow
		if !narrow && s.tab.Get() == 5 {
			s.tab.Set(0)
		}
		if err := s.rebuild(); err != nil {
			s.app.ShowError("Build Studio", err)
		}
	})
	return s, nil
}

func (s *studio) useTheme() error {
	profile := [...]yui.Theme{yui.Windows11, yui.System, yui.Fluent, yui.Material, yui.Cupertino, yui.DevTools}[s.themeIndex.Get()]
	mode := [...]yui.ColorMode{yui.SystemMode, yui.LightMode, yui.DarkMode}[s.modeIndex.Get()]
	accent := [...]uint32{0, 0x0078D4, 0x087F83, 0x774DA9}[s.accentIndex.Get()]
	return s.app.UseAppearance(yui.AppearanceOptions{Profile: profile, Mode: mode, Accent: accent,
		SystemAccent: profile == yui.Windows11, Density: yui.Density(s.densityIndex.Get())})
}

func (s *studio) applyTheme() {
	if err := s.useTheme(); err != nil {
		s.app.ShowError("Change theme", err)
		return
	}
	s.note("shell.theme", "change", themeNames[s.themeIndex.Get()])
}

func (s *studio) selectTheme(index int) { s.themeIndex.Set(index); s.applyTheme() }
func (s *studio) toggleDark() {
	if s.app.Appearance().Dark {
		s.modeIndex.Set(1)
	} else {
		s.modeIndex.Set(2)
	}
	s.applyTheme()
}

func (s *studio) rebuild() error {
	s.preview, s.inspector, s.source, s.docs, s.monitor = yui.NewRegion(nil), yui.NewRegion(nil), yui.NewRegion(nil), yui.NewRegion(nil), yui.NewRegion(nil)
	s.navRoot.Set(s.navigation())
	var searchFocus yui.FocusHandle
	search := s.app.SearchBox(s.ctx, "Search catalog", s.search, 120*time.Millisecond, func(string) {
		s.navRoot.Set(s.navigation())
		if s.page.Get() == overviewID {
			s.replace(s.catalogTiles, s.catalogGrid())
		}
	}).HideLabel().Placeholder("Search demos or widgets").FocusWith(&searchFocus)
	themes := make([]yui.MenuItem, len(themeNames))
	for i, name := range themeNames {
		themes[i] = yui.MenuItem{Label: name, Action: func() { s.selectTheme(i) }}
	}
	menuBar := yui.MenuBar(
		yui.MenuItem{Label: "File", Children: []yui.MenuItem{{Label: "Reset demo", Action: s.reset}, {Label: "Exit", Action: s.app.Close}}},
		yui.MenuItem{Label: "View", Children: []yui.MenuItem{
			{Label: "Theme", Children: themes},
			{Label: "Toggle light / dark", Action: s.toggleDark}, {Label: "Toggle event monitor", Action: s.toggleMonitor},
		}},
		yui.MenuItem{Label: "Widgets", Children: []yui.MenuItem{
			{Label: "Search", Action: func() { searchFocus.Focus(s.app) }}, {Label: "Catalog", Action: func() { s.open(overviewID); s.selectTab(0) }},
		}},
		yui.MenuItem{Label: "Help", Children: []yui.MenuItem{
			{Label: "About Studio", Action: func() { s.app.Alert("GoYUI Studio", "Native widget showcase and playground.") }},
			{Label: "Documentation", Action: func() { s.selectTab(4) }},
		}})
	controls := yui.Box(yui.BoxStyle{Horizontal: true, Gap: 6, Align: yui.Center, Surface: yui.Raised},
		frame(100, 0, yui.Toolbar(49, yui.ToolAction{Label: "Reset demo", Action: s.reset})),
		frame(220, 0, search), yui.Expanded(yui.Column()),
		frame(130, 0, yui.DropdownWith("", "Design system", themeNames, s.themeIndex, func(int, string) { s.applyTheme() })),
		frame(195, 0, yui.Toolbar(49, yui.ToolAction{Label: "Light / dark", Action: s.toggleDark},
			yui.ToolAction{Label: "Events", Action: s.toggleMonitor})))
	navigation := yui.Tree("Showcase pages", s.navRoot, s.navSelection, s.open)
	tabs := []yui.Tab{
		{Label: "Preview", Content: s.preview}, {Label: "Go", Content: s.source}, {Label: "YAML", Disabled: true},
		{Label: "JSON", Disabled: true}, {Label: "Documentation", Content: s.docs},
	}
	if s.narrow {
		tabs = append(tabs, yui.Tab{Label: "Inspector", Content: s.inspector})
	}
	center := yui.Tabs(tabs, s.tab, s.selectTab)
	if !s.narrow {
		center = yui.Split(center, s.inspector, 375, 246, s.ratio)
	}
	body := yui.Split(yui.Outline(navigation), center, navigationMinWidth, 620, s.leftRatio)
	if s.events.visible {
		s.replace(s.monitor, s.events.panel())
	}
	status := yui.Box(yui.BoxStyle{Horizontal: true, Gap: 18, PaddingX: 16, PaddingY: 8, Surface: yui.Raised},
		yui.TextFunc(func() string { return s.active().title + "  ·  Job " + s.jobs.status.Get() }, yui.Observe(s.page), yui.Observe(s.jobs.status)).Size(12),
		yui.Expanded(yui.TextFunc(s.message.Get, yui.Observe(s.message)).Size(12)),
		yui.TextFunc(func() string { return fmt.Sprintf("%d events", s.events.count.Get()) }, yui.Observe(s.events.count)).Size(12))
	s.mountPage()
	s.selectTab(s.tab.Get())
	return s.app.SetContent(yui.Column().Children(menuBar, controls, yui.Expanded(body), s.monitor, status))
}

func (s *studio) selectTab(index int) {
	if s.tab.Get() != index {
		s.tab.Set(index)
	}
	s.preview.SetVisible(index == 0)
	s.source.SetVisible(index == 1)
	s.docs.SetVisible(index == 4)
	s.inspector.SetVisible(!s.narrow || index == 5)
}

func (s *studio) mountPage() {
	d := s.active()
	s.catalogTiles, s.layoutView, s.jobs.indicator, s.jobs.logPane = nil, nil, nil, nil
	s.replace(s.preview, scroll(d.preview()))
	var pane yui.Component = yui.Text("Select a demo with editable properties.")
	if d.inspector != nil {
		pane = d.inspector()
	}
	s.replace(s.inspector, scroll(yui.Column().Gap(16).Padding(18).Children(heading("Inspector"), pane)))
	s.replace(s.source, s.sourcePane(d.source))
	s.replace(s.docs, yui.ScrollContent(s.documentation(d), false, nil))
}

func (s *studio) navigation() yui.TreeNode {
	root := yui.TreeNode{ID: "showcase", Label: "Showcase", Expanded: true}
	query := strings.ToLower(strings.TrimSpace(s.search.Get()))
	for _, d := range s.demos {
		if s.matchesDemo(d, query) {
			root.Children = append(root.Children, yui.TreeNode{ID: d.id, Label: d.title})
		}
	}
	if len(root.Children) == 0 {
		root.Label = "No matching demos"
	}
	return root
}

func (s *studio) matchesDemo(d demo, query string) bool {
	if strings.Contains(strings.ToLower(d.title), query) {
		return true
	}
	for _, id := range d.widgets {
		if s.catalog[id].matches(query) {
			return true
		}
	}
	if d.id == overviewID {
		for _, id := range s.shellWidgets {
			if s.catalog[id].matches(query) {
				return true
			}
		}
	}
	return false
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
				s.jobs.job.Cancel()
			}
			if s.page.Get() == chartsID {
				s.charts.pause()
			}
			if s.page.Get() == feedbackID {
				s.feedback.clearToast()
			}
			if s.page.Get() == graphicsID {
				s.graphics.pause()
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

func (s *studio) reset() { d := s.active(); d.reset(); s.note("shell.reset", "activate", d.title) }

func (s *studio) note(id, kind, value string) { s.events.record(s.page.Get(), id, kind, value, "Info") }

func (s *studio) replace(region *yui.Region, content yui.Component) {
	if region != nil {
		if err := region.Replace(content); err != nil {
			s.message.Set(err.Error())
		}
	}
}

func action(title string, click func()) *yui.ButtonBuilder {
	return yui.Button(title).OnClick(click).Secondary().Small()
}

func card(children ...yui.Component) yui.Component {
	return yui.Box(yui.BoxStyle{Gap: 12, PaddingX: 18, PaddingY: 18, Radius: 8, Align: yui.Stretch, Surface: yui.Raised, Border: true}, children...)
}
func frame(width, height int, child yui.Component) yui.Component {
	return yui.Box(yui.BoxStyle{Width: width, Height: height, Align: yui.Stretch}, child)
}
func heading(text string) *yui.TextBuilder       { return yui.Text(text).Size(22).Bold() }
func label(text string) *yui.TextBuilder         { return yui.Text(text).Size(13).Bold() }
func scroll(content yui.Component) yui.Component { return yui.ScrollContent(content, false, nil) }

// Use one mounted view so the compositor's boundary caches cannot paint over
// the active tab when a previously visible view retains a cached surface.
func (s *studio) previewTabs(tabs []yui.Tab, selected yui.Value[int], onSelect func(int)) yui.Component {
	headers := make([]yui.Tab, len(tabs))
	for i, tab := range tabs {
		headers[i] = yui.Tab{Label: tab.Label, Disabled: tab.Disabled}
	}
	content := yui.NewRegion(yui.Outline(tabs[selected.Get()].Content))
	bar := yui.Tabs(headers, selected, func(index int) {
		s.replace(content, yui.Outline(tabs[index].Content))
		if onSelect != nil {
			onSelect(index)
		}
	})
	return yui.Column().Gap(5).Children(frame(0, 48, bar), yui.Expanded(content))
}

func wrapping(children ...yui.Component) yui.Component {
	items := make([]yui.FlexItem, len(children))
	for i, child := range children {
		items[i] = yui.FlexItem{Content: child}
	}
	return yui.Flex(8, true, yui.Start, items...)
}

func insetList(list yui.Component) yui.Component {
	return yui.Box(yui.BoxStyle{PaddingY: 8, Align: yui.Stretch}, list)
}
