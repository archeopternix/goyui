package showcase

import (
	"fmt"
	"strconv"

	yui "github.com/archeopternix/goyui"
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
	d.studio.replace(d.studio.layoutView, d.sample(d.current))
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
	if err := d.studio.layoutView.Replace(d.sample(next)); err != nil {
		d.feedback.Set(err.Error())
		return
	}
	d.current = next
	d.feedback.Set("Preview updated.")
	d.studio.note("layout.settings", "apply", fmt.Sprintf("%d tracks · %d padding · %d gap · %d grow", next.columns, next.padding, next.gap, next.grow))
}

func (d *layoutDemo) inspector() yui.Component {
	field := func(title string, value yui.Value[string]) yui.Component {
		return yui.TextField(title).Bind(value).MaxLength(5).OnSubmit(func(string) { d.apply() })
	}
	return yui.Column().Gap(10).Children(field("Padding · 0–40", d.padding), field("Gap · 0–32", d.gap),
		field("Grid columns · 1–4", d.columns), field("Flex grow · 0–4", d.grow), label("Alignment"),
		yui.DropdownWith("", "Cross-axis alignment", []string{"Start", "Center", "End"}, d.align, nil),
		yui.Checkbox("Wrap flex items", d.wrap), action("Apply layout", d.apply).Primary(), yui.BoundLabel(d.feedback))
}
func (d *layoutDemo) preview() yui.Component {
	d.studio.layoutView = yui.NewRegion(d.sample(d.current))
	return yui.Column().Padding(22).Gap(14).Children(heading("Layout playground"), d.studio.layoutView)
}
func (d *layoutDemo) sample(cfg layoutSettings) yui.Component {
	s := d.studio
	align := []yui.Alignment{yui.Start, yui.Center, yui.End}[cfg.align]
	tile := func(text string, width int) yui.Component {
		return yui.Box(yui.BoxStyle{Width: width, PaddingX: 12, PaddingY: 9, Radius: 5, Surface: yui.AccentTint}, label(text))
	}
	row := yui.Row().Gap(cfg.gap).Padding(cfg.padding).Align(align).Children(tile("Fixed", 0), yui.Expanded(tile("Expanded", 0)), tile("Fixed", 0))
	column := yui.Column().Gap(cfg.gap).Padding(cfg.padding).Align(align).Children(tile("First", 0), tile("Second", 0))
	cells := make([]yui.Component, 0, 8)
	for i := 1; i <= 8; i++ {
		cells = append(cells, tile(fmt.Sprintf("Cell %d", i), 0))
	}
	grid := yui.Grid(cfg.columns).Gap(cfg.gap).Padding(cfg.padding).Children(cells...)
	flex := yui.Flex(cfg.gap, cfg.wrap, align,
		yui.FlexItem{Content: tile("Grow", 120), Grow: float32(cfg.grow)}, yui.FlexItem{Content: tile("Item two", 120)},
		yui.FlexItem{Content: tile("Item three", 120)}, yui.FlexItem{Content: tile("Item four", 120)})
	activate := action("Activate card", func() {
		d.activations.Set(d.activations.Get() + 1)
		s.note("layout.stack.action", "activate", fmt.Sprint(d.activations.Get()))
	})
	stack := yui.Stack(yui.End, yui.Box(yui.BoxStyle{Height: 66, PaddingX: 10, PaddingY: 4, Radius: 5, Surface: yui.AccentTint}, activate),
		yui.Badge(d.activations, true))
	lines := make([]yui.Component, 0, 18)
	for i := 1; i <= 18; i++ {
		lines = append(lines, yui.Text(fmt.Sprintf("Overflow row %02d", i)).Size(13))
	}
	overflow := yui.ScrollContent(yui.Column().Gap(8).Children(lines...), false, func(_, y float32) { s.note("layout.scroll", "scroll", fmt.Sprintf("%.0f dp", y)) })
	return yui.Column().Gap(14).Children(card(label("HBox · Expanded"), row), card(label("VBox"), column), card(label("Grid"), grid),
		card(label("Flexbox"), yui.Column().Padding(cfg.padding).Children(flex)), card(label("Stack"), stack),
		card(label("ScrollView"), frame(0, 140, overflow)))
}
