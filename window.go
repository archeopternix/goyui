package yui

import (
	"errors"
	"fmt"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/theme/cupertino"
	"github.com/gogpu/ui/theme/devtools"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// Theme selects the native palette and control painters.
type Theme uint8

const (
	// Fluent uses the Fluent light theme.
	Fluent Theme = iota
	// Material uses the Material 3 light theme.
	Material
	// Cupertino uses the Cupertino design system.
	Cupertino
	// DevTools uses the DevTools design system.
	DevTools
)

type painters struct {
	palette    *theme.Theme
	material   *material3.Theme
	button     button.Painter
	field      textfield.Painter
	check      checkbox.Painter
	selectItem dropdown.Painter
}

func (t Theme) resolve() (*theme.Theme, painters, error) {
	return t.resolveMode(false, 0)
}

func (t Theme) resolveMode(dark bool, accent uint32) (*theme.Theme, painters, error) {
	var p painters
	switch t {
	case Fluent:
		var options []fluent.Option
		if accent != 0 {
			options = append(options, fluent.WithAccentColor(widget.Hex(accent)))
		}
		f := fluent.NewTheme(options...)
		if dark {
			f = fluent.NewDarkTheme(options...)
		}
		p.palette, p.button, p.field = f.AsTheme(), fluent.ButtonPainter{Theme: f}, fluent.TextFieldPainter{Theme: f}
		p.check, p.selectItem = fluent.CheckboxPainter{Theme: f}, fluent.DropdownPainter{Theme: f}
	case Material:
		if accent == 0 {
			accent = 0x6750A4
		}
		m := material3.New(widget.Hex(accent))
		if dark {
			m = material3.NewDark(widget.Hex(accent))
		}
		p.palette, p.button, p.field = m.AsTheme(), material3.ButtonPainter{Theme: m}, material3.TextFieldPainter{Theme: m}
	case Cupertino:
		c, palette := cupertino.NewTheme(), theme.DefaultLight()
		if dark {
			c, palette = cupertino.NewDarkTheme(), theme.DefaultDark()
		}
		palette.Name = "Cupertino"
		palette.Colors.Background, palette.Colors.Surface = c.Colors.SystemBackground, c.Colors.SecondarySystemBackground
		palette.Colors.OnSurface, palette.Colors.OnBackground = c.Colors.Label, c.Colors.Label
		palette.Colors.Primary, palette.Colors.OnPrimary = c.Colors.Accent, c.Colors.OnAccent
		palette.Colors.Divider, palette.Colors.Outline = c.Colors.Separator, c.Colors.OpaqueSeparator
		p.palette, p.button, p.field = palette, cupertino.ButtonPainter{Theme: c}, cupertino.TextFieldPainter{Theme: c}
	case DevTools:
		d := devtools.NewTheme()
		if dark {
			d = devtools.NewDarkTheme()
		}
		p.palette, p.button, p.field = d.AsTheme(), devtools.ButtonPainter{Theme: d}, devtools.TextFieldPainter{Theme: d}
	default:
		return nil, painters{}, fmt.Errorf("unknown theme %d", t)
	}
	c := p.palette.Colors
	m := material3.New(c.Primary)
	if dark {
		m = material3.NewDark(c.Primary)
	}
	m.Colors.Primary, m.Colors.OnPrimary = c.Primary, c.OnPrimary
	m.Colors.Background, m.Colors.OnBackground = c.Background, c.OnBackground
	m.Colors.Surface, m.Colors.OnSurface = c.Surface, c.OnSurface
	m.Colors.SurfaceContainer, m.Colors.SurfaceContainerLow = c.Surface, c.Surface
	m.Colors.SurfaceVariant, m.Colors.OnSurfaceVariant = c.SurfaceVariant, c.OnSurface
	m.Colors.Outline, m.Colors.OutlineVariant = c.Outline, c.Divider
	p.material = m
	if p.check == nil {
		p.check, p.selectItem = material3.CheckboxPainter{Theme: m}, material3.DropdownPainter{Theme: m}
	}
	return p.palette, p, nil
}

// WindowBuilder configures the application's native window and root column.
type WindowBuilder struct {
	title         string
	width, height int
	design        *Theme
	root          LayoutBuilder
	onClose       func() bool
}

// Window creates a Fluent Go window builder.
func Window(title string) *WindowBuilder {
	return &WindowBuilder{title: title, width: 800, height: 600}
}

// Size sets the initial content size in logical pixels.
func (w *WindowBuilder) Size(width, height int) *WindowBuilder {
	w.width, w.height = width, height
	return w
}

// Theme overrides the application's default design system for this window.
func (w *WindowBuilder) Theme(design Theme) *WindowBuilder {
	w.design = &design
	return w
}

// Children sets the contents of the root column.
func (w *WindowBuilder) Children(children ...Component) *WindowBuilder {
	w.root.Children(children...)
	return w
}

// Padding sets the space around the root column in logical pixels.
func (w *WindowBuilder) Padding(pixels int) *WindowBuilder {
	w.root.Padding(pixels)
	return w
}

// Gap sets the space between items in the root column in logical pixels.
func (w *WindowBuilder) Gap(pixels int) *WindowBuilder {
	w.root.Gap(pixels)
	return w
}

// OnClose sets a short UI-thread callback that returns whether the window may close.
func (w *WindowBuilder) OnClose(guard func() bool) *WindowBuilder {
	w.onClose = guard
	return w
}

// Run validates the window and runs it on the calling thread. Call it from main.
func (w *WindowBuilder) Run() error { return New().RunWindow(w) }

// RunWindow validates, mounts and runs a single window. Call it from main.
func (a *App) RunWindow(w *WindowBuilder) error {
	if a.started.Load() {
		return errors.New("application can only run once")
	}
	if w == nil {
		return errors.New("nil window")
	}
	if w.width <= 0 || w.height <= 0 {
		return errors.New("window width and height must be positive")
	}
	design := a.design
	if w.design != nil {
		design = *w.design
	}
	palette, p, err := design.resolve()
	if err != nil {
		return err
	}
	node, err := w.root.Build()
	if err != nil {
		return fmt.Errorf("build window %q: %w", w.title, err)
	}
	root, err := node.native(p)
	if err != nil {
		return fmt.Errorf("build window %q: %w", w.title, err)
	}
	if host := a.host.Load(); host != nil {
		host.SetTitle(w.title)
		a.windowWidth, a.windowHeight = w.width, w.height
		a.SetTheme(palette)
	} else {
		a.init(gogpu.DefaultConfig().WithTitle(w.title).WithSize(w.width, w.height), palette)
	}
	if w.onClose != nil {
		a.OnCloseRequest(w.onClose)
	}
	a.SetRoot(root)
	if err := a.Run(); err != nil {
		return fmt.Errorf("run window %q: %w", w.title, err)
	}
	return nil
}
