package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
	"strings"

	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/core/chip"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/layout"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
	"golang.org/x/image/draw"
)

//go:embed assets/overview.png
var overviewPNG []byte

//go:embed catalog.go demo_input.go demo_layout.go demo_jobs.go
var sources embed.FS

type widgetSpec struct {
	id, category, summary string
	partial               bool
}

const coreInventory = "Button Checkbox Radio TextField Dropdown Slider ListView GridView TreeView DataTable LineChart ScrollView TabView SplitView Collapsible Docking Toolbar Menu Stripe TitleBar ProgressBar Progress Dialog Popover Badge Chip GPUView Box HBox VBox Text Image Expanded RepaintBoundary Flexbox Grid Stack"
const componentInventory = "FilePicker DirectoryPicker FileDropZone LogPreview LogViewer JobActions JobProgress StatusBar Notification Toast SearchBox SettingsPanel Wizard TextArea MarkdownViewer"

func phaseARegistry() map[string]widgetSpec {
	specs := []widgetSpec{
		{"Button", "Inputs", "Filled, outlined, text and tonal actions, plus a disabled control.", false},
		{"Checkbox", "Inputs", "A two-way checked value and an indeterminate example.", false},
		{"Radio", "Inputs", "A group with stable option IDs and one selected value.", false},
		{"TextField", "Inputs", "Two-way text binding with change, validation and submit.", false},
		{"Dropdown", "Inputs", "A labeled selection with a live value and change event.", false},
		{"Slider", "Inputs", "A bounded numeric value with step increments and live feedback.", false},
		{"Box", "Layout", "Padding, backgrounds and outlines group related controls.", false},
		{"HBox", "Layout", "Children arranged horizontally with adjustable alignment and spacing.", false},
		{"VBox", "Layout", "Children arranged vertically with adjustable alignment and spacing.", false},
		{"Grid", "Layout", "Responsive cells on configurable fractional column tracks.", false},
		{"Flexbox", "Layout", "Native flex layout with gap, wrapping and an adjustable grow factor.", false},
		{"Stack", "Layout", "A badge overlaid on content with normal hit testing below it.", false},
		{"Expanded", "Layout", "A child fills the remaining space next to a fixed sibling.", false},
		{"ScrollView", "Layout", "A viewport provides access to overflow content.", false},
		{"Text", "Display", "Headings and live labels show the current state.", false},
		{"Image", "Display", "Embedded raster artwork drawn through the native canvas.", false},
		{"Badge", "Display", "A live total is shown over a preview card.", false},
		{"Chip", "Display", "Toggle a category to filter the catalog.", false},
		{"ProgressBar", "Display", "Completed mock items drive a normalized progress bar.", false},
		{"Progress", "Display", "A circular spinner indicates job activity.", false},
		{"TreeView", "Navigation", "The shell tree selects a demo and follows the catalog search.", true},
		{"SplitView", "Navigation", "Resizable studio panes with minimum widths.", true},
		{"TabView", "Navigation", "Switch preview, native source, documentation and narrow inspector.", true},
		{"Toolbar", "Navigation", "Hosts frequently used shell commands.", true},
		{"Menu", "Navigation", "Native-canvas menu groups studio commands.", true},
		{"Dialog", "Navigation", "The About command opens a native-canvas modal.", true},
		{"ListView", "Display", "Virtual rows show the bounded event history.", true},
		{"LogPreview", "Components", "Shows the five latest job log lines.", false},
		{"LogViewer", "Components", "Page through a temporary log, follow its tail and copy text.", false},
		{"JobActions", "Components", "Simulate, start, cancel and retry one cooperative job.", false},
		{"JobProgress", "Components", "Reports numeric progress and the terminal result.", false},
		{"StatusBar", "Components", "Shows the active page, job state, feedback and event count.", false},
		{"SearchBox", "Components", "An immediate local filter in the shell. Debounced component coverage is later.", true},
	}
	result := make(map[string]widgetSpec, len(specs))
	for _, spec := range specs {
		result[spec.id] = spec
	}
	return result
}

func decodeArtwork() (image.Image, error) {
	img, err := png.Decode(bytes.NewReader(overviewPNG))
	if err != nil {
		return nil, fmt.Errorf("decode Overview artwork: %w", err)
	}
	return img, nil
}

func (s *studio) overview() widget.Widget {
	var filters []widget.Widget
	var selectors []*chip.Widget
	categories := []string{"", "Inputs", "Layout", "Display", "Navigation", "Components"}
	for _, id := range categories {
		name := id
		if name == "" {
			name = "All"
		}
		control := chip.New(chip.Label(name), chip.Selectable(true), chip.Selected(s.category == id),
			chip.PainterOpt(material3.ChipPainter{Theme: s.widgetTheme}),
			chip.OnSelectedChanged(func(selected bool) {
				if selected {
					s.category = id
				} else {
					s.category = ""
				}
				s.note("overview.category", "select", name)
				for i, item := range selectors {
					item.SetSelected(categories[i] == s.category)
				}
				s.catalogTiles.Replace(s.catalogGrid())
			}))
		selectors = append(selectors, control)
		filters = append(filters, control)
	}
	demonstrated := 0
	for _, spec := range s.registry {
		if !spec.partial {
			demonstrated++
		}
	}
	art := &artworkView{ImageWidget: primitives.Image(nil).Alt("Teal glass and brushed metal shapes on a blue work surface"), original: s.artwork}
	title := primitives.HBox(heading("Widget catalog"), badge.New(badge.Count(len(s.registry)), badge.Max(99),
		badge.PainterOpt(material3.BadgePainter{Theme: s.widgetTheme}))).
		Gap(10).CrossAlign(primitives.CrossAxisCenter)
	s.catalogTiles = yui.Slot(s.catalogGrid())
	total := len(strings.Fields(coreInventory)) + len(strings.Fields(componentInventory))
	return primitives.VBox(heading("GoYUI Studio"), art, title,
		primitives.Text(fmt.Sprintf("%d of %d in the Studio catalog · %d demonstrated", len(s.registry), total, demonstrated)),
		wrapping(filters...), s.catalogTiles).
		Gap(14).Padding(22).CrossAlign(primitives.CrossAxisStretch)
}

func (s *studio) catalogGrid() widget.Widget {
	query := strings.ToLower(strings.TrimSpace(s.search.Get()))
	var entries []widget.Widget
	for _, id := range strings.Fields(coreInventory + " " + componentInventory) {
		spec, registered := s.registry[id]
		if s.category != "" && (!registered || spec.category != s.category) ||
			!strings.Contains(strings.ToLower(id+" "+spec.summary), query) {
			continue
		}
		status := "Planned"
		if registered {
			status = "Demonstrated"
			if spec.partial {
				status = "Partial"
			}
		}
		entries = append(entries, s.card(label(id), primitives.Text(status).FontSize(12)))
	}
	if len(entries) == 0 {
		return primitives.Text("No matching widgets.")
	}
	return yui.Arrange(&layout.GridLayout{Columns: []layout.GridTrack{layout.FractionTrack(1), layout.FractionTrack(1)},
		ColumnGap: 10, RowGap: 10}, layout.DefaultStyle(), entries...)
}

// The pinned Image widget supplies accessibility, but its Draw method paints
// a placeholder. Studio uses the native public canvas to display the asset.
type artworkView struct {
	*primitives.ImageWidget
	original image.Image
	scaled   *image.RGBA
}

func (a *artworkView) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := min(float32(850), c.MaxWidth)
	size := c.Constrain(geometry.Sz(width, min(width/2, 270)))
	a.SetBounds(geometry.FromPointSize(a.Bounds().Min, size))
	dst := image.Rect(0, 0, int(size.Width), int(size.Height))
	if !dst.Empty() && (a.scaled == nil || a.scaled.Bounds() != dst) {
		a.scaled = image.NewRGBA(dst)
		src := a.original.Bounds()
		if h := src.Dx() * dst.Dy() / dst.Dx(); h < src.Dy() {
			src.Min.Y += (src.Dy() - h) / 2
			src.Max.Y = src.Min.Y + h
		}
		draw.ApproxBiLinear.Scale(a.scaled, dst, a.original, src, draw.Src, nil)
	}
	return size
}

func (a *artworkView) Draw(_ widget.Context, canvas widget.Canvas) {
	if a.scaled == nil {
		return
	}
	canvas.PushClipRoundRect(a.Bounds(), 8)
	canvas.DrawImage(a.scaled, a.Bounds().Min)
	canvas.PopClip()
}

func (s *studio) documentation(d demo) widget.Widget {
	rows := []widget.Widget{heading(d.title)}
	for _, id := range d.widgets {
		spec := s.registry[id]
		rows = append(rows, s.card(label(spec.id), primitives.Text(spec.summary).FontSize(13)))
	}
	return primitives.VBox(rows...).Gap(12).Padding(22).CrossAlign(primitives.CrossAxisStretch)
}

func (s *studio) sourcePane(name string) widget.Widget {
	source, err := sources.ReadFile(name)
	if err != nil {
		return primitives.Text("Source unavailable: " + name)
	}
	view := scrollview.New(codeText(string(source)), scrollview.DirectionOpt(scrollview.Both))
	return primitives.VBox(primitives.HBox(label(name), s.action("Copy Go source", func() {
		widget.ClipboardWrite(string(source))
		s.message.Set("Go source copied.")
	})).Gap(14).CrossAlign(primitives.CrossAxisCenter), primitives.Expanded(view)).
		Gap(10).Padding(16).CrossAlign(primitives.CrossAxisStretch)
}

func codeText(text string) widget.Widget {
	var rows []widget.Widget
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if line == "" {
			line = " "
		}
		rows = append(rows, primitives.Text(strings.ReplaceAll(line, "\t", "    ")).FontFamily("Consolas").FontSize(12))
	}
	return primitives.VBox(rows...).Gap(2)
}
