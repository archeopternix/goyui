# Window appearance and accessibility

GoYUI uses Fluent by default. Choose `System` to follow Windows appearance preferences. On other platforms, `System` uses Fluent. You can compare profiles, color modes, and spacing in [GoYUI Studio](../examples/showcase/README.md).

## Choose a profile

This example uses the `yui` import from the [quickstart](../README.md#fluent-go-quickstart).

```go
options := yui.AppearanceOptions{
	Profile: yui.System,
	Mode:    yui.SystemMode,
	Density: yui.Comfortable,
}

window := yui.Window("Preferences").Appearance(options).
	Padding(16).Gap(12).Children(
		yui.Text("Preferences").Size(22).Bold(),
		yui.TextField("Display name").Bind(yui.NewValue("")),
	)
```

| To change | Use |
|---|---|
| Visual style | Set `Profile` to `System`, `Windows11`, `Fluent`, `Material`, `Cupertino`, or `DevTools`. An explicit `Window.Theme` takes precedence over `Profile`. |
| Light or dark mode | Choose `LightMode` or `DarkMode`. On Windows, `SystemMode` follows the application color preference. |
| Accent | Set `Accent` to an RGB value such as `0x1D5FA8`. Leave it at zero to use the system accent with `System`, or set `SystemAccent: true` to request it with another profile. |
| Windows 11 spacing | Choose `Compact`, `Standard`, or `Comfortable`. Density affects buttons, fields, dropdown triggers, and panels. Explicit row heights remain under your control. |

To change a running window, update your copy of `options` and call `app.UseAppearance(options)` on the UI thread. Handle the returned error. Existing bindings stay connected. Use `app.Appearance()` to read the active colors, sizes, and accessibility preferences.

## Customize colors and sizes

Set `options.Styles` before passing the options to the window. Define foreground and background colors together so that text stays readable. This example changes the light palette and uses the profile’s dark palette.

```go
options.Styles = yui.StyleOverrides{
	Light: yui.StyleColors{
		Primary: yui.ColorPair{
			Foreground: yui.RGB(0xFFFFFF),
			Background: yui.RGB(0x1D5FA8),
		},
		Tint:   yui.RGB(0xDCEAF7),
		Helper: yui.RGB(0x526174),
	},
	Metrics: yui.StyleMetrics{
		BodySize:       15,
		ProgressHeight: 8,
		ProgressRadius: 4,
		Field: yui.FieldStyle{
			Height: 40, Radius: 8, LabelSize: 14, BoldLabel: true,
		},
	},
}
```

Use `Dark` for separate dark-mode colors. Transparent colors inherit the profile. Sizes use logical pixels. Use `Text("Details").Muted()` for secondary text and `Text("Drop a file here").Helper()` on an `AccentTint` surface.

## Keep the interface readable

- Use regular text for body copy and `Bold()` for emphasis. On Windows, regular text can use Segoe UI Variable or Segoe UI. Font availability and control type can affect text width, so allow room for longer labels.
- Windows high contrast takes precedence over custom colors. Include a text label for each status so users can distinguish states without relying on color.
- Read `app.Appearance().ReducedMotion` before adding animation. Keep a static progress value or status available.
- Try the smallest supported window with larger text and keyboard navigation. Keep focused controls visible and put long content in a scrollable area.

See [Multi-step forms and review lists](goyui_delta_concept.md) for a layout that keeps actions visible while the form scrolls.
