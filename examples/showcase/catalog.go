package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
	"strings"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/widgetspec"
)

//go:embed assets/overview.png
var overviewPNG []byte

//go:embed catalog.go demo_input.go demo_layout.go demo_jobs.go demo_files.go
var sources embed.FS

const coreInventory = "Button Checkbox Radio TextField Dropdown Slider ListView GridView TreeView DataTable LineChart ScrollView TabView SplitView Collapsible Docking Toolbar Menu Stripe TitleBar ProgressBar Progress Dialog Popover Badge Chip GPUView Box HBox VBox Text Image Expanded RepaintBoundary Flexbox Grid Stack"
const componentInventory = "FilePicker DirectoryPicker FileDropZone LogPreview LogViewer JobActions JobProgress StatusBar Notification Toast SearchBox SettingsPanel Wizard TextArea MarkdownViewer"

const (
	coveragePlanned      = "Planned"
	coverageDemonstrated = "Demonstrated"
	coveragePartial      = "Partial"
)

type catalogEntry struct {
	id, category, coverage, note string
	native                       widgetspec.Spec
}

func (e catalogEntry) matches(query string) bool {
	text := strings.Join([]string{e.id, e.category, e.coverage, e.note, e.native.Name, e.native.Summary, e.native.Constructor}, " ")
	return strings.Contains(strings.ToLower(text), query)
}

// Studio owns only the extent of its demonstrations and the mapping for
// capabilities shown through a differently named public component.
func studioCatalog(native yui.WidgetCatalog, demos []demo) (map[string]catalogEntry, []string, error) {
	inventory := strings.Fields(coreInventory + " " + componentInventory)
	entries := make(map[string]catalogEntry, len(inventory))
	for _, id := range inventory {
		if _, exists := entries[id]; exists {
			return nil, nil, fmt.Errorf("duplicate Studio inventory ID %q", id)
		}
		spec, _ := native.Lookup(strings.ToLower(id))
		entries[id] = catalogEntry{id: id, category: spec.Category, coverage: coveragePlanned, native: spec}
	}
	mark := func(id, coverage string) error {
		entry, exists := entries[id]
		if !exists {
			return fmt.Errorf("Studio demonstration references unknown inventory ID %q", id)
		}
		switch id {
		case "LogPreview":
			entry.native, _ = native.Lookup("logviewer")
			entry.category = "Components"
			entry.note = "The closed LogViewer shows the five latest entries."
		case "SearchBox":
			entry.native, _ = native.Lookup("textfield")
			entry.category = "Components"
			entry.note = "The shell uses TextField to filter the demo tree and catalog as you type."
		}
		if entry.native.ID == "" {
			return fmt.Errorf("Studio demonstration %q has no native widget descriptor", id)
		}
		entry.coverage = coverage
		entries[id] = entry
		return nil
	}
	for _, d := range demos {
		for _, id := range d.widgets {
			if err := mark(id, coverageDemonstrated); err != nil {
				return nil, nil, fmt.Errorf("catalog for %s: %w", d.title, err)
			}
		}
	}
	shell := []string{"TreeView", "TabView", "SplitView", "Toolbar", "Menu", "Dialog", "ListView", "SearchBox", "StatusBar"}
	for _, id := range shell {
		coverage := coveragePartial
		if id == "StatusBar" {
			coverage = coverageDemonstrated
		}
		if err := mark(id, coverage); err != nil {
			return nil, nil, fmt.Errorf("catalog for the Studio shell: %w", err)
		}
	}
	return entries, shell, nil
}

func decodeArtwork() (image.Image, error) {
	img, err := png.Decode(bytes.NewReader(overviewPNG))
	if err != nil {
		return nil, fmt.Errorf("decode Overview artwork: %w", err)
	}
	return img, nil
}

func (s *studio) overview() yui.Component {
	categories := []string{"", "Inputs", "Layout", "Display", "Navigation", "Components"}
	selectors := make([]yui.Value[bool], len(categories))
	filters := make([]yui.Component, 0, len(categories))
	for i, id := range categories {
		name := id
		if name == "" {
			name = "All"
		}
		selected := yui.NewValue(s.category.Get() == id)
		selectors[i] = selected
		filters = append(filters, yui.Chip(name, selected, func(on bool) {
			next := id
			if !on {
				next = ""
			}
			s.category.Set(next)
			s.note("overview.category", "select", name)
			for i, item := range selectors {
				item.Set(categories[i] == next)
			}
			s.replace(s.catalogTiles, s.catalogGrid())
		}))
	}
	counts := make(map[string]int, 3)
	for _, entry := range s.catalog {
		counts[entry.coverage]++
	}
	covered := counts[coverageDemonstrated] + counts[coveragePartial]
	art := yui.Image(s.artwork, "Teal glass and brushed metal shapes on a blue work surface", 850, 270, 8)
	title := yui.Row().Gap(10).Align(yui.Center).Children(heading("Widget catalog"), yui.Badge(yui.NewValue(covered), false))
	s.catalogTiles = yui.NewRegion(s.catalogGrid())
	return yui.Column().Gap(14).Padding(22).Children(heading("GoYUI Studio"), art, title,
		yui.Text(fmt.Sprintf("%d of %d covered · %d demonstrated · %d partial · %d planned", covered, len(s.catalog),
			counts[coverageDemonstrated], counts[coveragePartial], counts[coveragePlanned])),
		wrapping(filters...), s.catalogTiles)
}

func (s *studio) catalogGrid() yui.Component {
	query := strings.ToLower(strings.TrimSpace(s.search.Get()))
	category := s.category.Get()
	var entries []yui.Component
	for _, id := range strings.Fields(coreInventory + " " + componentInventory) {
		entry := s.catalog[id]
		if (category != "" && entry.category != category) || !entry.matches(query) {
			continue
		}
		entries = append(entries, card(label(entry.id), yui.Text(entry.coverage).Size(12)))
	}
	if len(entries) == 0 {
		return yui.Text("No matching widgets.")
	}
	return yui.Grid(2).Gap(10).Children(entries...)
}

func (s *studio) documentation(d demo) yui.Component {
	rows := []yui.Component{heading(d.title)}
	for _, id := range d.widgets {
		rows = append(rows, s.catalog[id].reference())
	}
	if d.id == overviewID {
		rows = append(rows, heading("Studio shell"))
		for _, id := range s.shellWidgets {
			rows = append(rows, s.catalog[id].reference())
		}
	}
	return yui.Column().Gap(12).Padding(22).Children(rows...)
}

func (entry catalogEntry) reference() yui.Component {
	spec := entry.native
	details := []yui.Component{label(entry.id), yui.Text(entry.coverage).Size(12), yui.Text(spec.Summary).Size(13)}
	if entry.note != "" {
		details = append(details, yui.Text(entry.note).Size(13))
	}
	details = append(details, yui.Text(spec.Example).Monospace().Size(13))
	if len(spec.Properties) > 0 {
		details = append(details, label("Properties"))
		for _, prop := range spec.Properties {
			text := fmt.Sprintf("%s (%s). %s", prop.Name, prop.Type, prop.Description)
			if prop.Required {
				text += " Required."
			}
			if prop.Default != "" {
				text += " Default " + prop.Default + "."
			}
			if prop.Binding != "" {
				text += " Binding direction is " + prop.Binding + "."
			}
			details = append(details, yui.Text(text).Size(13))
		}
	}
	if len(spec.Events) > 0 {
		details = append(details, label("Events"))
		for _, event := range spec.Events {
			details = append(details, yui.Text(fmt.Sprintf("%s (%s). %s", event.Name, event.Signature, event.Description)).Size(13))
		}
	}
	for _, section := range []struct{ title, body string }{
		{"Children and layout", spec.Children}, {"Availability", spec.Availability}, {"Lifecycle", spec.Lifecycle},
		{"Accessibility", spec.Accessibility}, {"Limitations", spec.Limitations},
	} {
		if section.body != "" {
			details = append(details, label(section.title), yui.Text(section.body).Size(13))
		}
	}
	return card(details...)
}

func (s *studio) sourcePane(name string) yui.Component {
	source, err := sources.ReadFile(name)
	if err != nil {
		return yui.Text("Source unavailable: " + name)
	}
	var rows []yui.Component
	for _, line := range strings.Split(strings.TrimSuffix(string(source), "\n"), "\n") {
		if line == "" {
			line = " "
		}
		rows = append(rows, yui.Text(strings.ReplaceAll(line, "\t", "    ")).Monospace().Size(12))
	}
	view := yui.ScrollContent(yui.Column().Gap(2).Align(yui.Start).Children(rows...), true, nil)
	return yui.Column().Gap(10).Padding(16).Children(yui.Row().Gap(14).Align(yui.Center).Children(label(name), action("Copy Go source", func() {
		if err := s.app.CopyText(string(source)); err != nil {
			s.message.Set(err.Error())
			return
		}
		s.message.Set("Go source copied.")
	})), yui.Expanded(view))
}
