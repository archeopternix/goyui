package yui

import (
	"fmt"
	"go/token"
	"maps"
	"slices"
	"strings"

	"github.com/archeopternix/goyui/internal/widgetinventory"
	"github.com/archeopternix/goyui/widgetspec"
)

// WidgetRegistry collects metadata before the application starts. Its zero value is ready to use.
type WidgetRegistry struct {
	specs map[string]widgetspec.Spec
}

// RegisterBusinessWidgets adds any missing business widget descriptors.
func RegisterBusinessWidgets(r *WidgetRegistry) error {
	return r.register(r.missingGroupSpecs(widgetinventory.Business()), false)
}

// RegisterMediaWidgets adds any missing media widget descriptors.
func RegisterMediaWidgets(r *WidgetRegistry) error {
	return r.register(r.missingGroupSpecs(widgetinventory.Media()), false)
}

func (r *WidgetRegistry) missingGroupSpecs(specs []widgetspec.Spec) []widgetspec.Spec {
	// These IDs are reserved for bundled descriptors. External IDs are namespaced.
	return slices.DeleteFunc(specs, func(spec widgetspec.Spec) bool {
		_, exists := r.specs[spec.ID]
		return exists
	})
}

// RegisterAll adds descriptors as a batch. External IDs must be namespaced.
func (r *WidgetRegistry) RegisterAll(specs ...widgetspec.Spec) error {
	return r.register(specs, true)
}

func (r *WidgetRegistry) register(specs []widgetspec.Spec, external bool) error {
	next := maps.Clone(r.specs)
	if next == nil {
		next = make(map[string]widgetspec.Spec, len(specs))
	}
	for _, spec := range specs {
		if !validWidgetID(spec.ID) || external && !strings.Contains(spec.ID, ".") {
			return fmt.Errorf("invalid widget ID %q", spec.ID)
		}
		if spec.Name == "" || spec.Category == "" || spec.Summary == "" ||
			spec.Package == "" || spec.Constructor == "" || spec.Example == "" {
			return fmt.Errorf("incomplete descriptor for widget %q", spec.ID)
		}
		if _, exists := next[spec.ID]; exists {
			return fmt.Errorf("duplicate widget ID %q", spec.ID)
		}
		if spec.ContractVersion == 0 {
			spec.ContractVersion = widgetspec.ContractVersion
		}
		if spec.ContractVersion != widgetspec.ContractVersion {
			return fmt.Errorf("widget %q uses unsupported descriptor version %d", spec.ID, spec.ContractVersion)
		}
		if err := validateWidgetFields(spec); err != nil {
			return fmt.Errorf("widget %q: %w", spec.ID, err)
		}
		next[spec.ID] = cloneWidgetSpec(spec)
	}
	r.specs = next
	return nil
}

func validateWidgetFields(spec widgetspec.Spec) error {
	if !token.IsIdentifier(spec.Constructor) {
		return fmt.Errorf("invalid constructor %q", spec.Constructor)
	}
	properties := make(map[string]bool, len(spec.Properties))
	for _, prop := range spec.Properties {
		if !token.IsIdentifier(prop.Name) || prop.Type == "" || prop.Description == "" || properties[prop.Name] {
			return fmt.Errorf("invalid or duplicate property %q", prop.Name)
		}
		properties[prop.Name] = true
	}
	events := make(map[string]bool, len(spec.Events))
	for _, event := range spec.Events {
		if !token.IsIdentifier(event.Name) || event.Signature == "" || event.Description == "" || events[event.Name] {
			return fmt.Errorf("invalid or duplicate event %q", event.Name)
		}
		events[event.Name] = true
	}
	return nil
}

func cloneWidgetSpec(spec widgetspec.Spec) widgetspec.Spec {
	spec.Properties = slices.Clone(spec.Properties)
	spec.Events = slices.Clone(spec.Events)
	return spec
}

func validWidgetID(id string) bool {
	for part := range strings.SplitSeq(id, ".") {
		if part == "" || part[0] < 'a' || part[0] > 'z' {
			return false
		}
		for _, char := range part[1:] {
			if !(char >= 'a' && char <= 'z' || char >= '0' && char <= '9' || char == '-') {
				return false
			}
		}
	}
	return true
}

// WidgetCatalog is a snapshot of registered widget metadata.
type WidgetCatalog struct {
	specs map[string]widgetspec.Spec
}

// Freeze captures the current descriptors independently of subsequent registrations.
func (r *WidgetRegistry) Freeze() WidgetCatalog { return WidgetCatalog{specs: r.specs} }

// Lookup finds a widget by its stable ID.
func (c WidgetCatalog) Lookup(id string) (widgetspec.Spec, bool) {
	spec, ok := c.specs[id]
	return cloneWidgetSpec(spec), ok
}

// Specs lists descriptors in ID order.
func (c WidgetCatalog) Specs() []widgetspec.Spec {
	ids := slices.Sorted(maps.Keys(c.specs))
	specs := make([]widgetspec.Spec, 0, len(ids))
	for _, id := range ids {
		specs = append(specs, cloneWidgetSpec(c.specs[id]))
	}
	return specs
}

func builtin(id, name, category, summary, example string) widgetspec.Spec {
	constructor, _, _ := strings.Cut(strings.TrimPrefix(example, "yui."), "(")
	return widgetspec.Spec{ID: id, Name: name, Category: category, Summary: summary,
		Package: "github.com/archeopternix/goyui", Constructor: constructor, Example: example,
		License: "MIT", SourceURL: "https://github.com/archeopternix/goyui",
		Lifecycle: "Create and update widgets on the UI thread. Widget subscriptions are released on unmount."}
}

// RegisterBuiltins adds descriptors for core, business, and media widgets in one batch.
func RegisterBuiltins(r *WidgetRegistry) error {
	filePicker := builtin("filepicker", "File picker", "Components", "Select and validate a single input file.", `yui.FilePicker(app, "Choose input", path, ".txt").Button()`)
	directoryPicker := builtin("directorypicker", "Directory picker", "Components", "Select a single directory.", `yui.DirectoryPicker(app, "Choose folder", path).Button()`)
	filePicker.Limitations = "Native picker calls are enabled on Windows and macOS."
	directoryPicker.Limitations = filePicker.Limitations
	dialog := builtin("dialog", "Dialog", "Navigation", "Show an informational dialog in the current window.", `app.Alert("About", "GoYUI Studio")`)
	dialog.Constructor = "Alert"
	specs := []widgetspec.Spec{
		builtin("button", "Button", "Inputs", "Activate a UI-thread callback with the mouse or keyboard.", `yui.Button("Save").Primary().OnClick(save)`),
		builtin("checkbox", "Checkbox", "Inputs", "Toggle a two-way Boolean binding.", `yui.Checkbox("Include notes", includeNotes)`),
		builtin("radio", "Radio", "Inputs", "Select one option by its stable ID.", `yui.Radio("Preset", options, selected, nil)`),
		builtin("dropdown", "Dropdown", "Inputs", "Select a label and bind its index.", `yui.Dropdown("Format", formats, selected)`),
		builtin("slider", "Slider", "Inputs", "Select a value in a numeric range.", `yui.Slider("Intensity", 0, 100, 1, level, nil)`),
		builtin("textfield", "Text field", "Inputs", "Edit, validate, and submit a single line of bound text.", `yui.TextField("Name").Bind(name)`),
		builtin("integerfield", "Integer field", "Inputs", "Edit a signed integer within inclusive bounds.", `yui.IntegerField("Count", count, -10, 100, changed)`),
		builtin("textarea", "Text area", "Inputs", "Edit multiline text with a two-way binding.", `yui.TextArea("Notes", notes)`),
		builtin("text", "Text", "Display", "Show text from a read-only signal.", "yui.BoundLabel(status)"),
		builtin("image", "Image", "Display", "Display a raster image with alternative text.", `yui.Image(image, "Sample artwork", 850, 270, 8)`),
		builtin("badge", "Badge", "Display", "Show a live count.", "yui.Badge(count, true)"),
		builtin("chip", "Chip", "Display", "Toggle a selectable chip.", `yui.Chip("Inputs", selected, nil)`),
		builtin("progressbar", "Progress bar", "Display", "Display normalized progress from zero to one.", "yui.ProgressBar(job.Progress())"),
		builtin("progress", "Progress indicator", "Display", "Show circular progress or an activity spinner.", "yui.Indicator(28, job.Progress(), true)"),
		builtin("box", "Box", "Layout", "Group components with optional sizing and surface styling.", "yui.Box(style, content)"),
		builtin("hbox", "Row", "Layout", "Lay out child components horizontally.", "yui.Row().Gap(8).Children(left, right)"),
		builtin("vbox", "Column", "Layout", "Lay out child components vertically.", "yui.Column().Gap(8).Children(top, bottom)"),
		builtin("grid", "Grid", "Layout", "Lay out children in equal-width columns.", "yui.Grid(2).Children(left, right)"),
		builtin("expanded", "Expanded", "Layout", "Fill the remaining space beside fixed children.", "yui.Expanded(content)"),
		builtin("flexbox", "Flexbox", "Layout", "Lay out flexible children in a row or wrapping rows.", "yui.Flex(8, true, yui.Start, items...)"),
		builtin("stack", "Stack", "Layout", "Overlay components in draw order.", "yui.Stack(yui.End, content, badge)"),
		builtin("panel", "Panel", "Layout", "Group related components in a bordered column.", "yui.Panel().Children(settings)"),
		builtin("separator", "Separator", "Layout", "Draw a horizontal divider.", "yui.Separator()"),
		builtin("scrollview", "Scroll", "Layout", "Scroll vertical overflow in a column.", "yui.Scroll().Children(content)"),
		builtin("treeview", "Tree", "Navigation", "Navigate a hierarchy by stable selection IDs.", `yui.Tree("Pages", root, selected, open)`),
		builtin("splitview", "Split", "Navigation", "Resize two panels independently of their contents.", "yui.Split(left, right, 150, 300, ratio)"),
		builtin("tabview", "Tabs", "Navigation", "Switch between labeled views.", "yui.Tabs(tabs, selected, nil)"),
		builtin("toolbar", "Toolbar", "Navigation", "Group commonly used commands.", "yui.Toolbar(49, actions...)"),
		builtin("menu", "Menu", "Navigation", "Arrange commands in menus and submenus.", "yui.MenuBar(menus...)"),
		dialog,
		builtin("listview", "List", "Display", "Display a virtualized list of text rows.", "yui.List(rows, selected, 25, nil)"),
		builtin("gridview", "Grid view", "Display", "Display a virtualized grid with a single selection.", `yui.GridView("Products", names, selected, nil)`),
		builtin("linechart", "Line chart", "Display", "Display a bounded live series.", `yui.LineChart("Signal", points, 60)`),
		builtin("collapsible", "Collapsible", "Navigation", "Show or hide a bound section.", `yui.Collapsible("Details", expanded, content, nil)`),
		builtin("stripe", "Stripe", "Navigation", "Select a command from a vertical rail.", "yui.Stripe(options, selected, onSelect)"),
		builtin("docking", "Docking", "Navigation", "Place tools beside a central workspace.", `yui.Dock(workspace, tools, "Tools", false)`),
		builtin("settingspanel", "Settings panel", "Components", "Group settings with apply and reset actions.", "yui.SettingsPanel(form, apply, reset)"),
		builtin("wizard", "Wizard", "Components", "Navigate a sequence of validated steps.", "yui.Wizard(current, steps, onStep, onFinish, onCancel)"),
		builtin("markdownviewer", "Markdown viewer", "Components", "Render basic Markdown without following links.", "yui.MarkdownViewer(markdown)"),
		builtin("repaintboundary", "Repaint boundary", "Layout", "Cache the drawing of a component subtree.", "yui.RepaintBoundary(content)"),
		builtin("notification", "Notification", "Components", "Show an actionable or dismissible message.", "yui.Notification(title, message, action, dismiss)"),
		builtin("toast", "Toast", "Components", "Show a short dismissible message.", "yui.Toast(message, dismiss)"),
		builtin("popover", "Popover", "Navigation", "Anchor dismissible content to a trigger.", `yui.Popover("Details", content, nil, nil)`),
		builtin("datatable", "Data table", "Display", "Display virtual rows and sortable columns.", `yui.DataTable("Products", columns, count, selected, cell, nil, sortRows)`),
		filePicker, directoryPicker,
		builtin("filedropzone", "File drop", "Components", "Validate individual dropped files with the same rules as the picker.", "yui.FilePicker(app, title, path).AcceptWindowDrops(enabled)"),
		builtin("jobactions", "Job actions", "Components", "Simulate, start, or cancel one cooperative background job.", "yui.JobActions(job, start)"),
		builtin("jobprogress", "Job progress", "Components", "Display normalized progress and the current job result.", "yui.JobProgress(job)"),
		builtin("logviewer", "Log viewer", "Components", "Preview, page, and copy a file-backed job log.", "yui.LogViewer(app, file)"),
		builtin("statusbar", "Status bar", "Components", "Display a bound status message.", "yui.StatusBar(message)"),
	}
	search := builtin("searchbox", "Search box", "Components", "Debounce edits before running a search.", `app.SearchBox(ctx, "Search", query, delay, search)`)
	search.Constructor = "SearchBox"
	gpu := builtin("gpuview", "GPU view", "Display", "Draw a triangle into a composited GPU texture.", "app.TriangleView(width, height, position, onError)")
	gpu.Constructor = "TriangleView"
	specs = append(specs, search, gpu)
	for i := range specs {
		describeBuiltin(&specs[i])
	}
	specs = append(specs, r.missingGroupSpecs(widgetinventory.Business())...)
	specs = append(specs, r.missingGroupSpecs(widgetinventory.Media())...)
	return r.register(specs, false)
}
