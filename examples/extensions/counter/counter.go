// Package counter demonstrates a native adapter and a composite in a consumer package.
package counter

import (
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/widgetspec"
	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/widget"
)

// Badge adapts the GoGPU badge without depending on GoYUI's internal types.
func Badge(count yui.Value[int]) yui.Component {
	return yui.NativeWithAppearance(func(appearance yui.AppearanceContext) widget.Widget {
		return badge.New(badge.CountSignal(count), badge.ShowZero(true), badge.PainterOpt(counterPainter{appearance}))
	})
}

type counterPainter struct{ appearance yui.AppearanceContext }

func (p counterPainter) PaintBadge(canvas widget.Canvas, state badge.PaintState) {
	style := p.appearance.Snapshot()
	state.ColorScheme = badge.BadgeColorScheme{
		Background: style.Accent, Label: style.OnAccent, DisabledBackground: style.Surface, DisabledLabel: style.MutedText,
	}
	badge.DefaultPainter{}.PaintBadge(canvas, state)
}

// Panel composes a heading, the native badge, and an action.
func Panel(count yui.Value[int]) yui.Component {
	return yui.Panel().Gap(8).Children(
		yui.Row().Gap(8).Children(yui.Label("Count"), Badge(count)),
		yui.Button("Increment").OnClick(func() { count.Set(count.Get() + 1) }),
	)
}

// Register describes both components for any host that imports this package.
func Register(registry *yui.WidgetRegistry) error {
	count := widgetspec.Property{Name: "count", Type: "yui.Value[int]", Required: true,
		Description: "Current integer count.", Binding: "two-way"}
	const packagePath = "github.com/archeopternix/goyui/examples/extensions/counter"
	badgeCount := count
	badgeCount.Binding = "from the application to the widget"
	return registry.RegisterAll(
		widgetspec.Spec{ID: "example.counter-badge", Name: "Counter badge", Category: "Display",
			Summary: "Show an integer using the GoGPU badge.", Package: packagePath,
			Constructor: "Badge", Example: "counter.Badge(count)", License: "MIT",
			Lifecycle:  "GoGPU releases the signal subscription when the badge unmounts.",
			Properties: []widgetspec.Property{badgeCount}},
		widgetspec.Spec{ID: "example.counter-panel", Name: "Counter panel", Category: "Components",
			Summary: "Display and increment a bound count.", Package: packagePath, Constructor: "Panel",
			Example: "counter.Panel(count)", License: "MIT", Properties: []widgetspec.Property{count}},
	)
}
