package main

import (
	"fmt"
	"strconv"

	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/core/badge"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/layout"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

type layoutSettings struct {
	padding, gap, columns, grow, align int
	wrap                               bool
}

func defaultLayout() layoutSettings {
	return layoutSettings{padding: 16, gap: 12, columns: 3, grow: 1, wrap: true}
}

type layoutDemo struct {
	studio      *studio
	current     layoutSettings
	padding     yui.Value[string]
	gap         yui.Value[string]
	columns     yui.Value[string]
	grow        yui.Value[string]
	align       yui.Value[int]
	wrap        yui.Value[bool]
	feedback    yui.Value[string]
	activations yui.Value[int]
}

func newLayoutDemo(s *studio) *layoutDemo {
	defaults := defaultLayout()
	return &layoutDemo{
		studio: s, current: defaults,
		padding: yui.NewValue(strconv.Itoa(defaults.padding)), gap: yui.NewValue(strconv.Itoa(defaults.gap)),
		columns: yui.NewValue(strconv.Itoa(defaults.columns)), grow: yui.NewValue(strconv.Itoa(defaults.grow)),
		align: yui.NewValue(defaults.align), wrap: yui.NewValue(defaults.wrap),
		feedback: yui.NewValue(""), activations: yui.NewValue(0),
	}
}

func (d *layoutDemo) reset() {
	d.current = defaultLayout()
	d.padding.Set(strconv.Itoa(d.current.padding))
	d.gap.Set(strconv.Itoa(d.current.gap))
	d.columns.Set(strconv.Itoa(d.current.columns))
	d.grow.Set(strconv.Itoa(d.current.grow))
	d.align.Set(d.current.align)
	d.wrap.Set(d.current.wrap)
	d.feedback.Set("")
	d.activations.Set(0)
	d.studio.layoutView.Replace(d.sample(d.current))
}

func boundedInt(name, value string, low, high int) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n < low || n > high {
		return 0, fmt.Errorf("%s must be between %d and %d.", name, low, high)
	}
	return n, nil
}

func (d *layoutDemo) apply() {
	next := layoutSettings{align: d.align.Get(), wrap: d.wrap.Get()}
	for _, field := range []struct {
		name, value string
		low, high   int
		target      *int
	}{
		{"Padding", d.padding.Get(), 0, 40, &next.padding},
		{"Gap", d.gap.Get(), 0, 32, &next.gap},
		{"Columns", d.columns.Get(), 1, 4, &next.columns},
		{"Grow", d.grow.Get(), 0, 4, &next.grow},
	} {
		value, err := boundedInt(field.name, field.value, field.low, field.high)
		if err != nil {
			d.feedback.Set(err.Error())
			d.studio.events.record(layoutID, "layout.settings", "validation", err.Error(), "Warning")
			return
		}
		*field.target = value
	}
	if next == d.current {
		d.feedback.Set("Preview is up to date.")
		return
	}
	view := d.sample(next)
	d.studio.layoutView.Replace(view)
	d.current = next
	d.feedback.Set("Preview updated.")
	d.studio.note("layout.settings", "apply", fmt.Sprintf("%d tracks · %d padding · %d gap · %d grow", next.columns, next.padding, next.gap, next.grow))
}

func (d *layoutDemo) inspector() widget.Widget {
	field := func(title string, value yui.Value[string]) widget.Widget {
		return primitives.VBox(label(title), d.studio.field(textfield.A11yLabel(title), textfield.ValueSignal(value),
			textfield.MaxLength(5), textfield.OnSubmit(func(string) { d.apply() }))).
			Gap(4).CrossAlign(primitives.CrossAxisStretch)
	}
	return primitives.VBox(field("Padding · 0–40", d.padding), field("Gap · 0–32", d.gap),
		field("Grid columns · 1–4", d.columns), field("Flex grow · 0–4", d.grow), label("Alignment"),
		dropdown.New(dropdown.Items("Start", "Center", "End"), dropdown.SelectedSignal(d.align), dropdown.A11yHint("Cross-axis alignment"),
			dropdown.PainterOpt(material3.DropdownPainter{Theme: d.studio.widgetTheme})),
		checkbox.New(checkbox.Label("Wrap flex items"), checkbox.CheckedSignal(d.wrap),
			checkbox.PainterOpt(material3.CheckboxPainter{Theme: d.studio.widgetTheme})),
		d.studio.action("Apply layout", d.apply, button.VariantOpt(button.Filled)),
		bindText(primitives.TextFn(d.feedback.Get).FontSize(13), watch(d.feedback))).
		Gap(10).CrossAlign(primitives.CrossAxisStretch)
}

func (d *layoutDemo) preview() widget.Widget {
	d.studio.layoutView = yui.Slot(d.sample(d.current))
	return primitives.VBox(heading("Layout playground"), d.studio.layoutView).
		Padding(22).Gap(14).CrossAlign(primitives.CrossAxisStretch)
}

func (d *layoutDemo) sample(cfg layoutSettings) widget.Widget {
	s := d.studio
	gap, padding := float32(cfg.gap), float32(cfg.padding)
	align := []primitives.CrossAxisAlignment{primitives.CrossAxisStart, primitives.CrossAxisCenter, primitives.CrossAxisEnd}[cfg.align]
	tile := func(text string) *primitives.BoxWidget {
		return primitives.Box(label(text)).PaddingXY(12, 9).
			Background(s.palette.Colors.Primary.WithAlpha(0.12)).Rounded(5)
	}
	row := primitives.HBox(tile("Fixed"), primitives.Expanded(tile("Expanded")), tile("Fixed")).
		Gap(gap).Padding(padding).CrossAlign(align)
	column := primitives.VBox(tile("First"), tile("Second")).Gap(gap).Padding(padding).CrossAlign(align)
	tracks := make([]layout.GridTrack, cfg.columns)
	for i := range tracks {
		tracks[i] = layout.FractionTrack(1)
	}
	var cells []widget.Widget
	for i := 1; i <= 8; i++ {
		cells = append(cells, tile(fmt.Sprintf("Cell %d", i)))
	}
	grid := yui.Arrange(&layout.GridLayout{Columns: tracks, ColumnGap: gap, RowGap: gap}, layout.DefaultStyle(), cells...)
	flexStyle := layout.DefaultStyle()
	flexStyle.Gap = gap
	if cfg.wrap {
		flexStyle.FlexWrap = layout.FlexWrapOn
	}
	flexStyle.AlignItems = []layout.AlignItems{layout.AlignItemsStart, layout.AlignItemsCenter, layout.AlignItemsEnd}[cfg.align]
	flex := yui.Arrange(&layout.FlexLayout{}, flexStyle,
		tile("Grow").Width(120), tile("Item two").Width(120), tile("Item three").Width(120), tile("Item four").Width(120)).
		ChildStyles(layout.DefaultStyle().WithFlex(float32(cfg.grow), 1, layout.Auto()))
	activate := s.action("Activate card", func() {
		d.activations.Set(d.activations.Get() + 1)
		s.note("layout.stack.action", "activate", fmt.Sprint(d.activations.Get()))
	})
	stack := yui.Arrange(&layout.StackLayout{Direction: layout.StackZ, Alignment: layout.StackAlignEnd}, layout.DefaultStyle(),
		primitives.Box(activate).Height(66).PaddingXY(10, 4).Background(s.palette.Colors.Primary.WithAlpha(0.12)).Rounded(5),
		badge.New(badge.CountSignal(d.activations), badge.ShowZero(true), badge.Max(99),
			badge.PainterOpt(material3.BadgePainter{Theme: s.widgetTheme})))
	lines := make([]widget.Widget, 0, 18)
	for i := 1; i <= 18; i++ {
		lines = append(lines, primitives.Text(fmt.Sprintf("Overflow row %02d", i)).FontSize(13))
	}
	overflow := scrollview.New(primitives.VBox(lines...).Gap(8), scrollview.OnScroll(func(_, y float32) {
		s.note("layout.scroll", "scroll", fmt.Sprintf("%.0f dp", y))
	}))
	return primitives.VBox(s.card(label("HBox · Expanded"), row), s.card(label("VBox"), column),
		s.card(label("Grid"), primitives.Box(grid).Padding(padding).CrossAlign(primitives.CrossAxisStretch)),
		s.card(label("Flexbox"), primitives.Box(flex).Padding(padding).CrossAlign(primitives.CrossAxisStretch)),
		s.card(label("Stack"), stack), s.card(label("ScrollView"), primitives.Box(overflow).Height(140))).
		Gap(14).CrossAlign(primitives.CrossAxisStretch)
}
