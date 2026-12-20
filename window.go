package yui

import (
	"errors"
	"fmt"

	"github.com/gogpu/gogpu"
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
	// Windows11 uses the opt-in Windows 11 appearance.
	Windows11
	// System uses the host's supported appearance profile and preferences.
	System
)

type painters struct {
	fixed *resolvedAppearance
	live  *appearanceSource
}

func (t Theme) resolve() (*theme.Theme, painters, error) {
	options := AppearanceOptions{Profile: t}
	var preferences systemPreferences
	if options.readsSystem() {
		preferences = readSystemPreferences()
	}
	p, err := options.resolve(preferences)
	if err != nil {
		return nil, painters{}, err
	}
	return p.fixed.palette, p, nil
}

type resolvedAppearance struct {
	controlPainters
	viewPainters
	palette   *theme.Theme
	tokens    AppearanceSnapshot
	fluent    *fluent.Theme
	material  *material3.Theme
	cupertino *cupertino.Theme
	devtools  *devtools.Theme
}

func resolvePainters(t Theme, dark bool, accent uint32, density Density, preferences systemPreferences) (painters, error) {
	p := new(resolvedAppearance)
	if t == Windows11 && preferences.highContrast {
		text := preferences.text
		dark = text.R+text.G+text.B > 1.5
	}
	switch t {
	case Fluent, Windows11:
		var options []fluent.Option
		if accent != 0 {
			options = append(options, fluent.WithAccentColor(widget.Hex(accent)))
		}
		f := fluent.NewTheme(options...)
		if dark {
			f = fluent.NewDarkTheme(options...)
		}
		if t == Windows11 {
			applyWindowsColors(&f.Colors, preferences)
		}
		p.palette, p.fluent = f.AsTheme(), f
		if t == Windows11 && !preferences.highContrast {
			p.palette.Colors.Divider = f.Colors.Surface.Lerp(f.Colors.OnSurface, .16)
		}
	case Material:
		if accent == 0 {
			accent = 0x6750A4
		}
		m := material3.New(widget.Hex(accent))
		if dark {
			m = material3.NewDark(widget.Hex(accent))
		}
		p.palette, p.material = m.AsTheme(), m
	case Cupertino:
		var options []cupertino.Option
		if accent != 0 {
			options = append(options, cupertino.WithAccentColor(widget.Hex(accent)))
		}
		c, palette := cupertino.NewTheme(options...), theme.DefaultLight()
		if dark {
			c, palette = cupertino.NewDarkTheme(options...), theme.DefaultDark()
		}
		palette.Name = "Cupertino"
		palette.Colors.Background, palette.Colors.Surface = c.Colors.SystemBackground, c.Colors.SecondarySystemBackground
		palette.Colors.OnSurface, palette.Colors.OnBackground = c.Colors.Label, c.Colors.Label
		palette.Colors.Primary, palette.Colors.OnPrimary = c.Colors.Accent, c.Colors.OnAccent
		palette.Colors.Divider, palette.Colors.Outline = c.Colors.Separator, c.Colors.OpaqueSeparator
		palette.Colors.Error, palette.Colors.Warning, palette.Colors.Success = c.Colors.SystemRed, c.Colors.SystemOrange, c.Colors.SystemGreen
		p.palette, p.cupertino = palette, c
	case DevTools:
		var options []devtools.Option
		if accent != 0 {
			options = append(options, devtools.WithAccentColor(widget.Hex(accent)))
		}
		d := devtools.NewTheme(options...)
		if dark {
			d = devtools.NewDarkTheme(options...)
		}
		p.palette, p.devtools = d.AsTheme(), d
	default:
		return painters{}, fmt.Errorf("unknown theme %d", t)
	}
	c := p.palette.Colors
	if p.material == nil {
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
	}
	p.tokens = AppearanceSnapshot{
		Profile: t, Dark: dark, Density: density,
		Background: c.Background, Surface: c.Surface, Text: c.OnSurface,
		MutedText: c.Surface.Lerp(c.OnSurface, .72), Outline: c.Outline, Divider: c.Divider,
		Accent: c.Primary, OnAccent: c.OnPrimary, Error: c.Error, Warning: c.Warning, Success: c.Success,
		Selection: c.Surface.Lerp(c.Primary, .3), FocusRing: c.Primary,
		BodySize: 14, ControlHeight: 32, ControlRadius: 4, PanelRadius: 6,
		PanelPadding: 12, FieldPadding: 7, Monospace: codeFont,
	}
	if t == Windows11 {
		p.tokens.SansSerif = systemSansSerif()
		p.tokens.HighContrast = preferences.highContrast
		p.tokens.ReducedMotion = preferences.reducedMotion
		p.tokens.Outline = p.fluent.Colors.StrokeDefault
		p.tokens.FocusRing = p.fluent.Colors.StrokeFocus
		p.tokens.MutedText = p.fluent.Colors.OnSurfaceSecond
		p.tokens.PanelRadius = 8
		switch density {
		case Compact:
			p.tokens.ControlHeight, p.tokens.PanelPadding, p.tokens.FieldPadding = 28, 8, 5
		case Comfortable:
			p.tokens.ControlHeight, p.tokens.PanelPadding, p.tokens.FieldPadding = 40, 16, 10
		}
	}
	p.setControlPainters()
	p.setViewPainters()
	return painters{fixed: p}, nil
}

func applyWindowsColors(c *fluent.ColorScheme, p systemPreferences) {
	if !p.highContrast {
		c.StrokeDefault = c.SurfaceTertiary.Lerp(c.OnSurface, .52)
		c.StrokeFocus = c.OnSurface
		c.OnAccent = contrastingInk(c.Accent)
		return
	}
	c.Surface, c.SurfaceSecondary, c.SurfaceTertiary = p.background, p.background, p.background
	c.OnSurface, c.OnSurfaceSecond = p.text, p.text
	c.StrokeDefault, c.StrokeFocus, c.StrokeDisable = p.text, p.text, p.disabled
	c.Accent, c.AccentHover, c.AccentPress = p.selection, p.selection, p.selection
	c.AccentLight, c.AccentDark, c.OnAccent = p.selection, p.selection, p.onSelection
	c.FillDefault, c.FillDisable = p.background, p.background
	c.FillSecond, c.FillTertiary = p.background.Lerp(p.text, .22), p.background.Lerp(p.text, .38)
}

// WindowBuilder configures the application's native window and root column.
type WindowBuilder struct {
	shortcuts           []Shortcut
	title               string
	width, height       int
	minWidth, minHeight int
	hasMinimum          bool
	design              *Theme
	appearance          *AppearanceOptions
	root                LayoutBuilder
	onClose             func() bool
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

// MinSize sets GoGPU's minimum window dimensions. Zero removes a limit.
func (w *WindowBuilder) MinSize(width, height int) *WindowBuilder {
	w.minWidth, w.minHeight, w.hasMinimum = width, height, true
	return w
}

// Theme overrides the application's default design system for this window.
func (w *WindowBuilder) Theme(design Theme) *WindowBuilder {
	w.design = &design
	return w
}

// Appearance configures this window's initial appearance.
func (w *WindowBuilder) Appearance(options AppearanceOptions) *WindowBuilder {
	w.appearance = &options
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
	if w.minWidth < 0 || w.minHeight < 0 {
		return errors.New("minimum window dimensions cannot be negative")
	}
	options := AppearanceOptions{Profile: a.design}
	if w.appearance != nil {
		options = *w.appearance
	}
	if w.design != nil {
		options.Profile = *w.design
	}
	var preferences systemPreferences
	if options.readsSystem() {
		preferences = readSystemPreferences()
	}
	p, err := options.resolve(preferences)
	if err != nil {
		return err
	}
	node, err := w.root.Build()
	if err != nil {
		return fmt.Errorf("build window %q: %w", w.title, err)
	}
	p.live = &a.contentStyle
	previous := a.contentStyle.Swap(p.fixed)
	root, err := node.native(p)
	if err != nil {
		a.contentStyle.Store(previous)
		return fmt.Errorf("build window %q: %w", w.title, err)
	}
	a.appearance, a.preferences = options, preferences
	a.keys.bindings = append(a.keys.bindings, w.shortcuts...)
	palette := p.fixed.palette
	if host := a.host.Load(); host != nil {
		host.SetTitle(w.title)
		if w.hasMinimum {
			host.SetMinSize(w.minWidth, w.minHeight)
		}
		a.windowWidth, a.windowHeight = w.width, w.height
		a.SetTheme(palette)
	} else {
		cfg := gogpu.DefaultConfig().WithTitle(w.title).WithSize(w.width, w.height)
		if w.hasMinimum {
			cfg = cfg.WithMinSize(w.minWidth, w.minHeight)
		}
		a.init(cfg, palette)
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
