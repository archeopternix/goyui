package yui

import (
	"fmt"
	"sync/atomic"

	"github.com/gogpu/ui/widget"
)

// ColorMode selects how an appearance resolves its light or dark palette.
type ColorMode uint8

const (
	// DefaultMode uses the profile's default color mode.
	DefaultMode ColorMode = iota
	// SystemMode follows the system's application color preference.
	SystemMode
	// LightMode explicitly selects a light palette.
	LightMode
	// DarkMode explicitly selects a dark palette.
	DarkMode
)

// Density selects the default spacing of Windows 11 controls.
type Density uint8

const (
	// Standard uses the default control spacing.
	Standard Density = iota
	// Compact reduces spacing and control height.
	Compact
	// Comfortable increases spacing and control height.
	Comfortable
)

// AppearanceOptions configures a window's profile and preference overrides.
// Accent is an RGB hex value. Zero uses the profile or system default.
type AppearanceOptions struct {
	Profile      Theme
	Mode         ColorMode
	Accent       uint32
	SystemAccent bool
	Density      Density
	Styles       StyleOverrides
}

// AppearanceSnapshot is a read-only copy of the active semantic colors and
// metrics. Sizes are in logical pixels.
type AppearanceSnapshot struct {
	Profile                     Theme
	Dark, HighContrast          bool
	ReducedMotion               bool
	Density                     Density
	Background, Surface, Text   widget.Color
	MutedText, Outline, Divider widget.Color
	Accent, OnAccent, Error     widget.Color
	Warning, Success            widget.Color
	Selection, FocusRing        widget.Color
	BodySize, ControlHeight     float32
	ControlRadius, PanelRadius  float32
	PanelPadding, FieldPadding  float32
	SansSerif, Monospace        string
	Colors                      StyleColors
	Metrics                     StyleMetrics
}

// AppearanceContext gives an appearance-aware native widget access to the
// active window appearance. Read it again when laying out or painting.
type AppearanceContext struct{ style painters }

// Snapshot returns the current appearance by value.
func (c AppearanceContext) Snapshot() AppearanceSnapshot {
	if style := c.style.current(); style != nil {
		return style.tokens
	}
	_, style, _ := Fluent.resolve()
	return style.fixed.tokens
}

type systemPreferences struct {
	dark, highContrast, reducedMotion bool
	accent                            uint32
	background, text, disabled        widget.Color
	selection, onSelection            widget.Color
}

func (o AppearanceOptions) resolve(preferences systemPreferences) (painters, error) {
	if o.Mode > DarkMode || o.Density > Comfortable || o.Accent > 0xffffff {
		return painters{}, fmt.Errorf("invalid appearance options: %+v", o)
	}
	profile := o.Profile
	if profile == System {
		profile = systemAppearanceProfile()
	}
	dark := o.Mode == DarkMode || (o.Mode == SystemMode || o.Mode == DefaultMode && o.Profile == System) && preferences.dark
	accent := o.Accent
	if accent == 0 && (o.SystemAccent || o.Profile == System) {
		accent = preferences.accent
	}
	p, err := resolvePainters(profile, dark, accent, o.Density, preferences)
	if err != nil {
		return painters{}, err
	}
	t := &p.fixed.tokens
	t.Metrics = o.Styles.Metrics
	if t.Metrics.BodySize > 0 {
		t.BodySize = t.Metrics.BodySize
	}
	if !preferences.highContrast {
		c := o.Styles.Light
		if dark {
			c = o.Styles.Dark
		}
		t.Colors = c
		t.Text = orColor(c.Text, t.Text)
		t.MutedText = orColor(c.Muted, t.MutedText)
		t.Divider = orColor(c.Border, t.Divider)
		t.FocusRing = orColor(c.Focus, t.FocusRing)
		t.Accent = orColor(c.Primary.Background, t.Accent)
		t.OnAccent = orColor(c.Primary.Foreground, t.OnAccent)
		if c.Background.A > 0 {
			t.Background = c.Background
			p.fixed.palette.Colors.Background = c.Background
		}
	}
	return p, nil
}

func (o AppearanceOptions) readsSystem() bool {
	return o.Profile == System || o.Profile == Windows11 || o.Mode == SystemMode || o.SystemAccent
}

type appearanceSource = atomic.Pointer[resolvedAppearance]

func (p painters) current() *resolvedAppearance {
	if p.live != nil {
		if current := p.live.Load(); current != nil {
			return current
		}
	}
	return p.fixed
}
