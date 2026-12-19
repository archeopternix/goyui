package yui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// TextFieldBuilder configures a single-line text field.
type TextFieldBuilder struct {
	id   string
	spec textFieldSpec
}

type textFieldSpec struct {
	label, placeholder string
	hint               string
	style              FieldStyle
	value              Value[string]
	onChange, onSubmit func(string)
	validate           func(string) string
	validateInput      func(string) string
	maxLength          int
	disabled           func() bool
	focus              *FocusHandle
	hideLabel          bool
	inputType          textfield.InputType
	applyValue         func(string)
	watch              func() widget.Unbinder
}

// FocusHandle targets a mounted text field without exposing the native widget.
type FocusHandle struct{ target *textfield.Widget }

// Focus requests keyboard focus on the UI thread after the field is mounted.
func (h *FocusHandle) Focus(app *App) {
	if h.target != nil && h.target.IsMounted() {
		app.Context().RequestFocus(h.target)
	}
}

// FocusIn focuses the mounted field using the current widget context.
func (h *FocusHandle) FocusIn(ctx widget.Context) {
	if ctx != nil && h.target != nil && h.target.IsMounted() {
		ctx.RequestFocus(h.target)
	}
}

// TextField creates a text field with a visible and accessible label.
func TextField(label string) *TextFieldBuilder {
	return &TextFieldBuilder{spec: textFieldSpec{label: label}}
}

// ID sets the text field's unique ID within the window.
func (b *TextFieldBuilder) ID(id string) *TextFieldBuilder {
	b.id = id
	return b
}

// Bind shares the text in both directions with the given value.
func (b *TextFieldBuilder) Bind(value Value[string]) *TextFieldBuilder {
	b.spec.value = value
	return b
}

// Placeholder sets the hint shown when the field is empty.
func (b *TextFieldBuilder) Placeholder(text string) *TextFieldBuilder {
	b.spec.placeholder = text
	return b
}

// MaxLength sets the maximum character count. Zero leaves it unlimited.
func (b *TextFieldBuilder) MaxLength(chars int) *TextFieldBuilder {
	b.spec.maxLength = chars
	return b
}

// DisabledWhen evaluates fn on the UI thread to determine whether editing is disabled.
func (b *TextFieldBuilder) DisabledWhen(fn func() bool) *TextFieldBuilder {
	b.spec.disabled = fn
	return b
}

// FocusWith associates a keyboard focus handle with this field.
func (b *TextFieldBuilder) FocusWith(handle *FocusHandle) *TextFieldBuilder {
	b.spec.focus = handle
	return b
}

// FocusHandle returns the existing handle or associates one with the field.
func (b *TextFieldBuilder) FocusHandle() *FocusHandle {
	if b.spec.focus == nil {
		b.spec.focus = &FocusHandle{}
	}
	return b.spec.focus
}

// HasText reports whether the bound draft contains non-whitespace input.
func (b *TextFieldBuilder) HasText() bool {
	return b.spec.value != nil && strings.TrimSpace(b.spec.value.Get()) != ""
}

// SetText sets the bound draft without running the field's edit callback.
func (b *TextFieldBuilder) SetText(text string) {
	if b.spec.value != nil {
		b.spec.value.Set(text)
	}
}

// Masked hides characters on screen and from accessibility value reporting.
func (b *TextFieldBuilder) Masked() *TextFieldBuilder {
	b.spec.inputType = textfield.TypePassword
	return b
}

// EmailInput gives the field the native email input type.
func (b *TextFieldBuilder) EmailInput() *TextFieldBuilder {
	b.spec.inputType = textfield.TypeEmail
	return b
}

// HideLabel keeps the accessible label and hides its visual text.
func (b *TextFieldBuilder) HideLabel() *TextFieldBuilder {
	b.spec.hideLabel = true
	return b
}

// OnChange sets the UI-thread callback for edits.
func (b *TextFieldBuilder) OnChange(fn func(string)) *TextFieldBuilder {
	b.spec.onChange = fn
	return b
}

// OnSubmit sets the UI-thread callback for valid submissions.
func (b *TextFieldBuilder) OnSubmit(fn func(string)) *TextFieldBuilder {
	b.spec.onSubmit = fn
	return b
}

// Validate sets a UI-thread validator that returns an empty message for valid input.
func (b *TextFieldBuilder) Validate(fn func(string) string) *TextFieldBuilder {
	b.spec.validate = fn
	return b
}

// ValidationError reports the current bound text's validation result.
func (b *TextFieldBuilder) ValidationError() error {
	if b.spec.value != nil {
		if message := b.spec.validationMessage(b.spec.value.Get()); message != "" {
			return errors.New(message)
		}
	}
	return nil
}

func (s textFieldSpec) validationMessage(text string) string {
	if s.validateInput != nil {
		if message := s.validateInput(text); message != "" {
			return message
		}
	}
	if s.validate != nil {
		return s.validate(text)
	}
	return ""
}

// Build snapshots the field configuration, retaining any shared value.
func (b *TextFieldBuilder) Build() (Node, error) {
	if b == nil {
		return Node{}, errors.New("nil text field")
	}
	if b.spec.maxLength < 0 {
		return Node{}, errors.New("text field length must be nonnegative")
	}
	return Node{ID: b.id, Spec: b.spec}, nil
}

// FieldStyle sets the field and label metrics in logical pixels.
type FieldStyle struct {
	Height, Radius, LabelSize float32
	BoldLabel                 bool
}

// Style overrides the window's field style.
func (b *TextFieldBuilder) Style(style FieldStyle) *TextFieldBuilder { b.spec.style = style; return b }

// TrailingHint reserves space outside the editable value.
func (b *TextFieldBuilder) TrailingHint(hint string) *TextFieldBuilder { b.spec.hint = hint; return b }

func (s textFieldSpec) nativeWidget(p painters, _ []widget.Widget) widget.Widget {
	style := s.style
	if style == (FieldStyle{}) {
		style = p.current().tokens.Metrics.Field
	}
	var painter textfield.Painter = controlPainter{p}
	if style != (FieldStyle{}) || s.hint != "" {
		painter = &fieldPainter{controlPainter: controlPainter{p}}
	}
	var appearanceView *appearanceField
	options := []textfield.Option{
		textfield.A11yLabel(s.label), textfield.Placeholder(s.placeholder), textfield.ValueSignal(s.value),
		textfield.InputTypeOpt(s.inputType), textfield.PainterOpt(painter), textfield.MaxLength(s.maxLength),
	}
	if s.applyValue != nil || s.onChange != nil || s.validate != nil || s.validateInput != nil {
		options = append(options, textfield.OnChange(func(text string) {
			if appearanceView != nil && p.current().tokens.Profile == Windows11 && appearanceView.hasError != appearanceView.field.HasError() {
				appearanceView.MarkNeedsLayout()
			}
			if s.applyValue != nil && s.validationMessage(text) == "" {
				s.applyValue(text)
			}
			if s.onChange != nil {
				s.onChange(text)
			}
		}))
	}
	if s.disabled != nil {
		options = append(options, textfield.DisabledFn(s.disabled))
	}
	if s.validate != nil || s.validateInput != nil {
		options = append(options, textfield.Validation(s.validationMessage))
	}
	if s.onSubmit != nil {
		options = append(options, textfield.OnSubmit(func(value string) {
			if s.validationMessage(value) == "" {
				s.onSubmit(value)
			}
		}))
	}
	field := textfield.New(options...)
	if s.focus != nil {
		s.focus.target = field
	}
	var content widget.Widget = field
	if s.hint != "" {
		hint := primitives.Text(s.hint).FontSize(13)
		content = newThemedBox(primitives.HBox(primitives.Expanded(field), hint).PaddingXY(8, 0).CrossAlign(primitives.CrossAxisCenter), p, func(box *primitives.BoxWidget, t AppearanceSnapshot) {
			hint.Color(t.MutedText).FontFamily(t.SansSerif)
			box.Rounded(style.Radius)
		})
	}
	if p.live != nil || p.current().tokens.Profile == Windows11 || style != (FieldStyle{}) || s.hint != "" {
		appearanceView = &appearanceField{Pane: Slot(content), field: field, appearance: AppearanceContext{p}, style: style, hasHint: s.hint != ""}
		if custom, ok := painter.(*fieldPainter); ok {
			appearanceView.custom = custom
		}
		content = appearanceView
	}
	if !s.hideLabel && s.label != "" {
		label := primitives.Text(s.label)
		if style.LabelSize > 0 {
			label.FontSize(style.LabelSize)
		}
		if style.BoldLabel {
			label.Bold()
		}
		group := primitives.VBox(label, content).Gap(4).CrossAlign(primitives.CrossAxisStretch)
		content = group
		if style != (FieldStyle{}) {
			content = newThemedBox(group, p, func(_ *primitives.BoxWidget, t AppearanceSnapshot) {
				label.Color(t.Text)
				if !style.BoldLabel {
					label.FontFamily(t.SansSerif)
				}
			})
		}
	}
	if s.watch != nil {
		pane := Slot(content)
		pane.watch = s.watch
		return pane
	}
	return content
}

type appearanceField struct {
	*Pane
	field      *textfield.Widget
	appearance AppearanceContext
	hasError   bool
	style      FieldStyle
	hasHint    bool
	custom     *fieldPainter
}

type fieldPainter struct {
	controlPainter
	hovered, disabled bool
}

func (p *fieldPainter) PaintTextField(c widget.Canvas, s *textfield.PaintState) {
	p.hovered, p.disabled = s.Hovered, s.Disabled
	t := p.current().tokens
	s.ColorScheme = textfield.TextFieldColorScheme{Background: t.Background, TextColor: t.Text, Placeholder: t.MutedText, CursorColor: t.Text, SelectionBg: t.Selection, DisabledBg: orColor(t.Colors.Disabled.Background, t.Surface), DisabledFg: orColor(t.Colors.Disabled.Foreground, t.MutedText)}
	// The enclosing frame owns the border. The backend retains caret and selection geometry.
	c.PushClip(s.ContentRect)
	textfield.DefaultPainter{}.PaintTextField(c, s)
	c.PopClip()
}
func (f *appearanceField) Draw(ctx widget.Context, c widget.Canvas) {
	if f.custom == nil {
		f.Pane.Draw(ctx, c)
		return
	}
	t := f.appearance.Snapshot()
	b := f.Bounds()
	if f.hasError {
		b.Max.Y -= t.BodySize + 6
	}
	r := f.style.Radius
	bg := t.Background
	if f.custom.disabled {
		bg = orColor(t.Colors.Disabled.Background, t.Surface)
	}
	c.DrawRoundRect(b, bg, r)
	f.Pane.Draw(ctx, c)
	border, width := t.Divider, float32(1)
	switch {
	case f.custom.disabled:
		border = t.Outline
	case f.field.HasError():
		border = t.Error
		if f.hasError {
			c.DrawText(f.field.ErrorMessage(), geometry.NewRect(b.Min.X, b.Max.Y, b.Width(), t.BodySize+6), t.BodySize, t.Error, false, widget.TextAlignLeft)
		}
	case f.field.IsFocused():
		border, width = t.FocusRing, 2
	case f.custom.hovered:
		border = orColor(t.Colors.FieldHover, t.Outline)
	}
	c.StrokeRoundRect(b, border, r, width)
}

func (f *appearanceField) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	style := f.appearance.Snapshot()
	if style.Profile != Windows11 && f.style.Height <= 0 && !f.hasHint {
		return f.Pane.Layout(ctx, limits)
	}
	f.hasError = f.field.HasError()
	var errorHeight float32
	if f.hasError {
		errorHeight = style.BodySize + 6
	}
	fieldLimits := limits
	fieldLimits.MinHeight = 0
	h := style.ControlHeight
	if f.style.Height > 0 {
		h = f.style.Height
	}
	size := f.Pane.Layout(ctx, fieldLimits.TightenHeight(h))
	size = limits.Constrain(geometry.Sz(size.Width, size.Height+errorHeight))
	f.SetBounds(geometry.FromPointSize(f.Bounds().Min, size))
	return size
}

// IntegerField edits a signed integer within the inclusive range.
func IntegerField(label string, value Value[int], minimum, maximum int, onChange func(int)) *TextFieldBuilder {
	return TypedTextField(label, value, strconv.Itoa, func(text string) (int, error) {
		number, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil {
			return 0, errors.New("enter a whole number")
		}
		if number < minimum || number > maximum {
			return 0, fmt.Errorf("enter a value from %d to %d", minimum, maximum)
		}
		return number, nil
	}, onChange)
}

// TypedTextField binds valid parsed edits to a value and retains invalid text as a draft.
func TypedTextField[T comparable](label string, value Value[T], format func(T) string, parse func(string) (T, error), onChange func(T)) *TextFieldBuilder {
	draft := NewValue(format(value.Get()))
	field := TextField(label).Bind(draft)
	field.spec.validateInput = func(text string) string {
		if _, err := parse(text); err != nil {
			return err.Error()
		}
		return ""
	}
	var editing bool
	field.spec.applyValue = func(text string) {
		next, err := parse(text)
		if err != nil || next == value.Get() {
			return
		}
		editing = true
		value.Set(next)
		editing = false
		if onChange != nil {
			onChange(next)
		}
	}
	field.spec.watch = func() widget.Unbinder {
		draft.Set(format(value.Get()))
		return unsubscribeBinding(value.SubscribeForever(func(next T) {
			if !editing {
				draft.Set(format(next))
			}
		}))
	}
	return field
}

// Label displays static text.
func Label(text string) Component {
	return Text(text)
}

// BoundLabel displays the current value of a text signal.
func BoundLabel(text state.ReadonlySignal[string]) Component {
	if text == nil {
		return Text("")
	}
	return TextFunc(text.Get, Observe(text))
}

// Checkbox displays a labeled toggle with a two-way binding.
func Checkbox(label string, checked Value[bool]) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return checkbox.New(checkbox.Label(label), checkbox.CheckedSignal(checked), checkbox.PainterOpt(controlPainter{p}))
	})
}

// CheckboxOptions supplies optional checkbox state and callbacks.
type CheckboxOptions struct {
	Disabled, Indeterminate bool
	EnabledWhen             state.ReadonlySignal[bool]
	OnChange                func(bool)
}

// CheckboxWith creates a checkbox with explicit interaction options.
func CheckboxWith(label string, checked Value[bool], config CheckboxOptions) Component {
	return nativeFactory(func(p painters) widget.Widget {
		options := []checkbox.Option{checkbox.Label(label), checkbox.CheckedSignal(checked),
			checkbox.Disabled(config.Disabled), checkbox.Indeterminate(config.Indeterminate),
			checkbox.OnToggle(config.OnChange), checkbox.PainterOpt(controlPainter{p})}
		if !config.Disabled && config.EnabledWhen != nil {
			options = append(options, checkbox.DisabledReadonlySignal(invertedBool{config.EnabledWhen}))
		}
		return checkbox.New(options...)
	})
}

// Dropdown binds a selection index to a fixed set of item labels.
func Dropdown(placeholder string, items []string, selected Value[int]) Component {
	return DropdownWith(placeholder, "", items, selected, nil)
}

// DropdownWith creates a dropdown with an accessible hint and change callback.
func DropdownWith(placeholder, hint string, items []string, selected Value[int], onChange func(int, string)) Component {
	items = slices.Clone(items)
	return nativeFactory(func(p painters) widget.Widget {
		options := []dropdown.Option{dropdown.Items(items...), dropdown.Placeholder(placeholder), dropdown.A11yHint(hint),
			dropdown.PainterOpt(controlPainter{p})}
		if selected == nil {
			options = append(options, dropdown.OnChange(onChange))
		} else {
			options = append(options, dropdown.Selected(selected.Get()), dropdown.OnChange(func(index int, value string) {
				selected.Set(index)
				if onChange != nil {
					onChange(index, value)
				}
			}))
		}
		return &appearanceDropdown{Widget: dropdown.New(options...), selected: selected, appearance: AppearanceContext{p}}
	})
}

// The pinned widget invalidates on external signal changes but only copies the
// signal's value at construction. Keep its selected index current while mounted.
type appearanceDropdown struct {
	*dropdown.Widget
	selected   ReadonlyValue[int]
	appearance AppearanceContext
}

func (d *appearanceDropdown) Mount(ctx widget.Context) {
	d.Widget.Mount(ctx)
	if scheduler := ctx.Scheduler(); d.selected != nil && scheduler != nil {
		d.AddBinding(state.BindToScheduler(d.selected, d, scheduler))
	}
}

func (d *appearanceDropdown) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	if style := d.appearance.Snapshot(); style.Profile == Windows11 {
		limits = limits.TightenHeight(style.ControlHeight)
	}
	return d.Widget.Layout(ctx, limits)
}

func (d *appearanceDropdown) Draw(ctx widget.Context, canvas widget.Canvas) {
	d.syncSelection()
	d.Widget.Draw(ctx, canvas)
}

func (d *appearanceDropdown) Event(ctx widget.Context, e event.Event) bool {
	d.syncSelection()
	return d.Widget.Event(dropdownFocusContext{ctx, d}, e)
}

func (d *appearanceDropdown) syncSelection() {
	if d.selected != nil {
		d.SetSelectedIndex(d.selected.Get())
	}
}

type dropdownFocusContext struct {
	widget.Context
	dropdown *appearanceDropdown
}

func (c dropdownFocusContext) RequestFocus(widget.Widget) { c.Context.RequestFocus(c.dropdown) }
