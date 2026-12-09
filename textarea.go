package yui

import (
	"slices"
	"sort"
	"strings"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/widget"
)

// TextArea creates a multiline editor with a two-way text binding.
// The editor preserves explicit line breaks and scrolls long lines horizontally.
func TextArea(label string, value Value[string]) Component {
	return nativeFactory(func(p painters) widget.Widget {
		binding := value
		if binding == nil {
			binding = NewValue("")
		}
		return newTextArea(p, label, binding, binding.Set)
	})
}

// ReadOnlyTextArea displays multiline text that users can select, copy, and scroll.
func ReadOnlyTextArea(label string, value ReadonlyValue[string]) Component {
	return nativeFactory(func(p painters) widget.Widget { return newTextArea(p, label, value, nil) })
}

func newTextArea(p painters, label string, value ReadonlyValue[string], update func(string)) widget.Widget {
	if value == nil {
		value = NewValue("")
	}
	edit := &textArea{label: label, value: value, update: update, appearance: AppearanceContext{p}, reveal: true}
	edit.SetVisible(true)
	edit.SetEnabled(true)
	edit.syncText()
	if label == "" {
		return edit
	}
	return primitives.VBox(primitives.Text(label), edit).Gap(4).CrossAlign(primitives.CrossAxisStretch)
}

// The pinned GoGPU text field lays out and navigates a single line.
// Use the canvas's shaped caret positions to keep multiline input aligned.
type textArea struct {
	widget.WidgetBase
	appearance    AppearanceContext
	label, text   string
	value         ReadonlyValue[string]
	update        func(string)
	runes         []rune
	lines         []int
	caret, anchor int
	top           int
	left          float32
	reveal        bool
	visibleCarets [][]float32
}

func (e *textArea) Mount(ctx widget.Context) {
	if scheduler := ctx.Scheduler(); scheduler != nil {
		e.AddBinding(state.BindToScheduler(e.value, e, scheduler))
	}
}

func (*textArea) Unmount() {}

func (e *textArea) syncText() {
	text := e.value.Get()
	if e.lines != nil && e.text == text {
		return
	}
	e.text = text
	e.runes = []rune(normalizeLineBreaks(text))
	e.lines = append(e.lines[:0], 0)
	for i, r := range e.runes {
		if r == '\n' {
			e.lines = append(e.lines, i+1)
		}
	}
	e.caret = min(e.caret, len(e.runes))
	e.anchor = min(e.anchor, len(e.runes))
	e.visibleCarets = nil
	e.reveal = true
}

func normalizeLineBreaks(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

func (e *textArea) IsFocusable() bool                 { return e.IsVisible() && e.IsEnabled() }
func (*textArea) Children() []widget.Widget           { return nil }
func (*textArea) AccessibilityRole() a11y.Role        { return a11y.RoleTextArea }
func (e *textArea) AccessibilityLabel() string        { return e.label }
func (*textArea) AccessibilityHint() string           { return "" }
func (e *textArea) AccessibilityValue() string        { return e.value.Get() }
func (*textArea) AccessibilityActions() []a11y.Action { return nil }
func (e *textArea) AccessibilityState() a11y.State {
	return a11y.State{Focused: e.IsFocused(), Hidden: !e.IsVisible(), Disabled: !e.IsEnabled(), ReadOnly: e.update == nil}
}

func (e *textArea) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if !c.HasBoundedWidth() {
		width = 320
	}
	style := e.appearance.Snapshot()
	return c.Constrain(geometry.Sz(width, 5*textAreaLineHeight(style)+2*style.FieldPadding))
}

func textAreaLineHeight(style AppearanceSnapshot) float32 { return style.BodySize * 1.5 }

func (e *textArea) area(style AppearanceSnapshot) geometry.Rect {
	return e.Bounds().Inset(geometry.UniformInsets(style.FieldPadding))
}

func (e *textArea) lineFor(pos int) int {
	return sort.Search(len(e.lines), func(i int) bool { return e.lines[i] > pos }) - 1
}

func (e *textArea) lineEnd(line int) int {
	if line+1 == len(e.lines) {
		return len(e.runes)
	}
	return e.lines[line+1] - 1
}

func (e *textArea) lastTop(style AppearanceSnapshot) int {
	return max(0, len(e.lines)-max(1, int(e.area(style).Height()/textAreaLineHeight(style))))
}

func (e *textArea) Draw(ctx widget.Context, canvas widget.Canvas) {
	e.syncText()
	resolved := e.appearance.style.current()
	style := resolved.tokens
	if ctx != nil {
		if palette, ok := ctx.ThemeProvider().(*theme.Theme); ok && palette != nil && palette != resolved.palette {
			colors := palette.Colors
			style.Surface, style.Text, style.Outline, style.FocusRing = colors.Surface, colors.OnSurface, colors.Outline, colors.Primary
			style.Selection = colors.Surface.Lerp(colors.Primary, .3)
		}
	}
	lineHeight := textAreaLineHeight(style)
	bounds, area := e.Bounds(), e.area(style)
	if area.IsEmpty() {
		return
	}
	focused := e.IsFocused()
	border := style.Outline
	if focused {
		border = style.FocusRing
	}
	fill := style.Surface
	if e.update == nil {
		fill = style.Background
	}
	canvas.DrawRoundRect(bounds, fill, style.ControlRadius)
	canvas.StrokeRoundRect(bounds, border, style.ControlRadius, 1)
	if focused && style.Profile == Windows11 {
		canvas.StrokeRoundRect(bounds.Inset(geometry.UniformInsets(2)), border, max(0, style.ControlRadius-2), 1)
	}
	canvas.PushClip(area)
	defer canvas.PopClip()

	cursorLine := e.lineFor(e.caret)
	rows := max(1, int(area.Height()/lineHeight))
	if e.reveal {
		e.top = max(cursorLine-rows+1, min(e.top, cursorLine))
	}
	e.top = min(e.top, e.lastTop(style))
	e.visibleCarets = e.visibleCarets[:0]
	low, high := min(e.anchor, e.caret), max(e.anchor, e.caret)
	for line := e.top; line < min(len(e.lines), e.top+rows+1); line++ {
		start, end := e.lines[line], e.lineEnd(line)
		offsets := areaCaretOffsets(canvas, string(e.runes[start:end]), end-start, style.BodySize)
		e.visibleCarets = append(e.visibleCarets, offsets)
	}
	if e.reveal {
		offset := e.visibleCarets[cursorLine-e.top][e.caret-e.lines[cursorLine]]
		e.left = max(offset-area.Width()+2, min(e.left, offset))
		e.reveal = false
	}
	for row, offsets := range e.visibleCarets {
		line := e.top + row
		start, end := e.lines[line], e.lineEnd(line)
		x, y := area.Min.X-e.left, area.Min.Y+float32(row)*lineHeight
		if a, b := max(low, start), min(high, end); focused && high > low && a <= b {
			width := offsets[b-start] - offsets[a-start]
			if high > end && line+1 < len(e.lines) {
				width += 5
			}
			if width > 0 {
				canvas.DrawRect(geometry.NewRect(x+offsets[a-start], y, width, lineHeight), style.Selection)
			}
		}
		canvas.DrawText(string(e.runes[start:end]), geometry.NewRect(x, y, max(area.Width()+e.left, offsets[len(offsets)-1]+1), lineHeight),
			style.BodySize, style.Text, false, widget.TextAlignLeft)
		if focused && line == cursorLine {
			canvas.DrawRect(geometry.NewRect(x+offsets[e.caret-start], y+2, 1, lineHeight-4), border)
		}
	}
}

func areaCaretOffsets(canvas widget.Canvas, text string, count int, fontSize float32) []float32 {
	if shaper, ok := canvas.(widget.TextCaretPositioner); ok {
		offsets := shaper.CaretOffsets(text, fontSize, false)
		if len(offsets) == count+1 {
			return offsets
		}
	}
	offsets := make([]float32, count+1)
	width := canvas.MeasureText(text, fontSize, false)
	for i := 1; i <= count; i++ {
		offsets[i] = width * float32(i) / float32(count)
	}
	return offsets
}

func (e *textArea) Event(ctx widget.Context, input event.Event) bool {
	if !e.IsFocusable() {
		return false
	}
	e.syncText()
	switch ev := input.(type) {
	case *event.KeyEvent:
		if !e.IsFocused() || ev.KeyType == event.KeyRelease || !e.key(ev) {
			return false
		}
		e.reveal = true
	case *event.MouseEvent:
		if ev.Button != event.ButtonLeft || ev.MouseType != event.MousePress && ev.MouseType != event.MouseDrag {
			return false
		}
		ctx.RequestFocus(e)
		style := e.appearance.Snapshot()
		area := e.area(style)
		row := max(0, int((ev.Position.Y-area.Min.Y)/textAreaLineHeight(style)))
		line := min(e.top+row, len(e.lines)-1)
		e.caret = e.lines[line]
		if row < len(e.visibleCarets) {
			offsets := e.visibleCarets[row]
			x := ev.Position.X - area.Min.X + e.left
			column := sort.Search(len(offsets)-1, func(i int) bool { return (offsets[i]+offsets[i+1])/2 >= x })
			e.caret += min(column, e.lineEnd(line)-e.lines[line])
		}
		if ev.MouseType == event.MousePress && !ev.Modifiers().IsShift() {
			e.anchor = e.caret
		}
		e.reveal = true
	case *event.WheelEvent:
		delta := int(ev.Delta.Y)
		if delta == 0 {
			return false
		}
		next := min(e.lastTop(e.appearance.Snapshot()), max(0, e.top+delta))
		if next == e.top {
			return false
		}
		e.top, e.reveal = next, false
	default:
		return false
	}
	e.SetNeedsRedraw(true)
	ctx.Invalidate()
	return true
}

func (e *textArea) key(ev *event.KeyEvent) bool {
	shift := ev.Modifiers().IsShift()
	shortcut := ev.Modifiers().HasAny(event.ModCtrl | event.ModSuper)
	start, end := min(e.caret, e.anchor), max(e.caret, e.anchor)
	if shortcut {
		switch ev.Key {
		case event.KeyA:
			e.anchor, e.caret = 0, len(e.runes)
			return true
		case event.KeyC, event.KeyX:
			if ev.Key == event.KeyX && e.update == nil {
				return true
			}
			if start < end {
				widget.ClipboardWrite(string(e.runes[start:end]))
				if ev.Key == event.KeyX {
					e.replace(start, end, "")
				}
			}
			return true
		case event.KeyV:
			if e.update != nil {
				if text := widget.ClipboardRead(); text != "" {
					e.replace(start, end, text)
				}
			}
			return true
		}
	}
	line, pos := e.lineFor(e.caret), e.caret
	switch ev.Key {
	case event.KeyLeft, event.KeyRight:
		if ev.Key == event.KeyLeft {
			pos = max(0, pos-1)
			if !shift && start != end {
				pos = start
			}
		} else {
			pos = min(len(e.runes), pos+1)
			if !shift && start != end {
				pos = end
			}
		}
	case event.KeyUp, event.KeyDown:
		target := max(0, line-1)
		if ev.Key == event.KeyDown {
			target = min(len(e.lines)-1, line+1)
		}
		pos = min(e.lineEnd(target), e.lines[target]+pos-e.lines[line])
	case event.KeyHome:
		pos = e.lines[line]
		if shortcut {
			pos = 0
		}
	case event.KeyEnd:
		pos = e.lineEnd(line)
		if shortcut {
			pos = len(e.runes)
		}
	case event.KeyBackspace, event.KeyDelete:
		if start == end {
			if ev.Key == event.KeyBackspace {
				start = max(0, start-1)
			} else {
				end = min(len(e.runes), end+1)
			}
		}
		e.replace(start, end, "")
		return true
	case event.KeyEnter, event.KeyNumpadEnter:
		e.replace(start, end, "\n")
		return true
	default:
		if ev.Rune < ' ' || shortcut && !ev.Modifiers().IsAlt() {
			return false
		}
		e.replace(start, end, string(ev.Rune))
		return true
	}
	e.caret = pos
	if !shift {
		e.anchor = pos
	}
	return true
}

func (e *textArea) replace(start, end int, text string) {
	if e.update == nil {
		return
	}
	insert := []rune(normalizeLineBreaks(text))
	if start == end && len(insert) == 0 {
		return
	}
	value := string(slices.Replace(e.runes, start, end, insert...))
	e.update(value)
	e.syncText()
	e.caret = min(start+len(insert), len(e.runes))
	e.anchor = e.caret
}
