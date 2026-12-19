package yui

import "github.com/gogpu/ui/widget"

// Color is an RGBA color used in presentation overrides.
type Color = widget.Color

// RGB converts a 0xRRGGBB value to an opaque color.
func RGB(hex uint32) Color { return widget.Hex(hex) }

// ColorPair keeps foreground and background overrides together.
type ColorPair struct{ Foreground, Background Color }

// StyleColors overrides semantic roles. Transparent values inherit the theme.
type StyleColors struct {
	Background, Text, Muted, Helper, Border, Focus, FieldHover, Tint, TintBorder                 Color
	Primary, PrimaryHover, PrimaryPressed, Secondary, SecondaryHover, SecondaryPressed, Disabled ColorPair
	Neutral, Success, Warning, Error                                                             ColorPair
	ProgressTrack                                                                                Color
}

// StyleMetrics sets logical pixel sizes. Zero preserves the profile default.
type StyleMetrics struct {
	BodySize, ProgressHeight, ProgressRadius float32
	Field                                    FieldStyle
}

// StyleOverrides configures presentation per window.
type StyleOverrides struct {
	Light, Dark StyleColors
	Metrics     StyleMetrics
}

func orColor(c, fallback Color) Color {
	if c.A == 0 {
		return fallback
	}
	return c
}
