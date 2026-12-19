package yui

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// StatusTone identifies a semantic status color.
type StatusTone uint8

const (
	// StatusNeutral marks an informational or pending status.
	StatusNeutral StatusTone = iota
	// StatusSuccess marks a completed check.
	StatusSuccess
	// StatusWarning marks a status that needs review.
	StatusWarning
	// StatusError marks a failed check.
	StatusError
)

// StatusChip displays a passive pill unless an action is supplied.
func StatusChip(label string, tone StatusTone, action func()) Component {
	return &TextBuilder{text: func() string { return label }, tone: func() StatusTone { return tone }, size: 13, activate: action}
}

// BoundStatusChip follows changes to both the label and the tone.
func BoundStatusChip(label ReadonlyValue[string], tone ReadonlyValue[StatusTone], action func()) Component {
	return &TextBuilder{text: label.Get, tone: tone.Get, bindings: []TextBinding{Observe(label), Observe(tone)}, size: 13, activate: action}
}

func statusColors(t AppearanceSnapshot, tone StatusTone) ColorPair {
	pair, ink := t.Colors.Neutral, t.Text
	switch tone {
	case StatusSuccess:
		pair, ink = t.Colors.Success, t.Success
	case StatusWarning:
		pair, ink = t.Colors.Warning, t.Warning
	case StatusError:
		pair, ink = t.Colors.Error, t.Error
	}
	if t.HighContrast {
		return ColorPair{t.Text, t.Background}
	}
	return ColorPair{orColor(pair.Foreground, t.Text), orColor(pair.Background, t.Background.Lerp(ink, .14))}
}

// Stepper presents a zero-based current step without owning navigation.
func Stepper(labels []string, current ReadonlyValue[int]) Component {
	names := slices.Clone(labels)
	return nativeFactory(func(p painters) widget.Widget {
		if len(names) == 0 || current == nil {
			return primitives.Text("")
		}
		index := func() int { return min(max(current.Get(), 0), len(names)-1) }
		text := primitives.TextFn(func() string { i := index(); return fmt.Sprintf("Step %d of %d: %s", i+1, len(names), names[i]) })
		return &stepView{signalLabel: &signalLabel[int]{text, current}, names: names, index: index, p: p}
	})
}

type stepView struct {
	*signalLabel[int]
	names   []string
	index   func() int
	p       painters
	widest  float32
	stacked bool
}

func (s *stepView) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	w := c.MaxWidth
	if !c.HasBoundedWidth() {
		w = float32(len(s.names)) * max(140, s.widest+64)
	}
	s.stacked = w < float32(len(s.names))*(s.widest+60)
	h := float32(36)
	if s.stacked {
		h = float32(len(s.names)) * 36
	}
	return c.Constrain(geometry.Sz(w, h))
}

func (s *stepView) Draw(_ widget.Context, c widget.Canvas) {
	b, t, i := s.Bounds(), s.p.current().tokens, s.index()
	regular, bold := labelFont(t, t.BodySize, false), labelFont(t, t.BodySize, true)
	widest := float32(0)
	for _, name := range s.names {
		widest = max(widest, measureLabel(c, name, regular), measureLabel(c, name, bold))
	}
	if widest != s.widest {
		s.widest = widest
		s.MarkNeedsLayout()
	}
	cell := b.Width() / float32(len(s.names))
	c.PushClip(b)
	defer c.PopClip()
	for j, name := range s.names {
		x, y := b.Min.X+(float32(j)+.5)*cell-(widest+32)/2+12, b.Center().Y
		if s.stacked {
			x, y = b.Min.X+14, b.Min.Y+float32(j)*36+18
		}
		center := geometry.Pt(x, y)
		ink, line := t.Text, t.Divider
		if j < i {
			line = t.Accent
		}
		if j < len(s.names)-1 {
			if s.stacked {
				c.DrawLine(geometry.Pt(x, y+12), geometry.Pt(x, y+24), line, 3)
			} else if cell > widest+52 {
				c.DrawLine(geometry.Pt(x+widest+28, y), geometry.Pt(x+cell-20, y), line, 3)
			}
		}
		number := labelFont(t, 13, true)
		if j <= i {
			c.DrawCircle(center, 12, t.Accent)
			number.Color = t.OnAccent
		} else {
			ink = t.MutedText
			number.Color = ink
			c.StrokeCircle(center, 11, ink, 2)
		}
		if j < i {
			c.DrawLine(geometry.Pt(x-5, y), geometry.Pt(x-1, y+4), number.Color, 2)
			c.DrawLine(geometry.Pt(x-1, y+4), geometry.Pt(x+6, y-4), number.Color, 2)
		} else {
			drawLabel(c, strconv.Itoa(j+1), geometry.NewRect(x-12, y-12, 24, 24), number)
		}
		label := labelFont(t, t.BodySize, j == i)
		label.Color, label.Align = ink, widget.TextAlignLeft
		drawLabel(c, name, geometry.NewRect(x+20, y-16, max(0, b.Max.X-x-20), 32), label)
	}
}

// VirtualRows builds only the visible read-only rows of a fixed-height list.
// Use the same row layout for the header and preview to share column sizing.
func VirtualRows(label string, count, height int, row func(int) Component) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return listview.New(
			listview.A11yLabel(label), listview.ItemCount(max(0, count)),
			listview.FixedItemHeight(float32(max(1, height))), listview.PainterOpt(themedList{p}),
			listview.SelectionModeOpt(listview.SelectionSingle), listview.SelectedIndexSignal(NewValue(-1)),
			listview.BuildItem(func(item listview.ItemContext) widget.Widget {
				w, err := buildContent(row(item.Index), p)
				if err == nil {
					return w
				}
				return primitives.Text(fmt.Sprintf("Row %d: %v", item.Index+1, err))
			}))
	})
}
