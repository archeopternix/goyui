package yui

import (
	"context"
	"errors"
	"strings"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// ButtonBuilder configures a native button.
type ButtonBuilder struct {
	id   string
	spec buttonSpec
}

type buttonSpec struct {
	text        string
	variant     button.Variant
	disabled    bool
	enabledWhen state.ReadonlySignal[bool]
	onClick     func()
	textValue   state.ReadonlySignal[string]
	small       bool
	explicit    bool
	destructive bool
}

// Button creates a button with the given label.
func Button(text string) *ButtonBuilder { return &ButtonBuilder{spec: buttonSpec{text: text}} }

// ID sets the button's unique ID within the window.
func (b *ButtonBuilder) ID(id string) *ButtonBuilder {
	b.id = id
	return b
}

// Primary gives the button a filled appearance.
func (b *ButtonBuilder) Primary() *ButtonBuilder {
	b.spec.variant = button.Filled
	b.spec.explicit, b.spec.destructive = true, false
	return b
}

// Destructive gives a potentially destructive action the profile's error color.
func (b *ButtonBuilder) Destructive() *ButtonBuilder {
	b.spec.variant = button.Filled
	b.spec.explicit, b.spec.destructive = true, true
	return b
}

// Secondary gives the button an outlined appearance.
func (b *ButtonBuilder) Secondary() *ButtonBuilder {
	b.spec.variant = button.Outlined
	b.spec.explicit, b.spec.destructive = true, false
	return b
}

// TextOnly displays the button without a filled or outlined background.
func (b *ButtonBuilder) TextOnly() *ButtonBuilder {
	b.spec.variant = button.TextOnly
	b.spec.explicit, b.spec.destructive = true, false
	return b
}

// Tonal gives the button a secondary filled appearance.
func (b *ButtonBuilder) Tonal() *ButtonBuilder {
	b.spec.variant = button.Tonal
	b.spec.explicit, b.spec.destructive = true, false
	return b
}

// Small selects the compact control size.
func (b *ButtonBuilder) Small() *ButtonBuilder {
	b.spec.small = true
	return b
}

// BindText binds the button's display label.
func (b *ButtonBuilder) BindText(text state.ReadonlySignal[string]) *ButtonBuilder {
	b.spec.textValue = text
	return b
}

// Disabled sets whether the button is always disabled.
func (b *ButtonBuilder) Disabled(disabled bool) *ButtonBuilder {
	b.spec.disabled = disabled
	return b
}

// EnabledWhen binds the button's enabled state to a value.
func (b *ButtonBuilder) EnabledWhen(value Value[bool]) *ButtonBuilder {
	if value == nil {
		return b.EnabledWhenReadonly(nil)
	}
	return b.EnabledWhenReadonly(value.AsReadonly())
}

// EnabledWhenReadonly binds the button's enabled state to a read-only signal.
func (b *ButtonBuilder) EnabledWhenReadonly(value state.ReadonlySignal[bool]) *ButtonBuilder {
	b.spec.enabledWhen = value
	return b
}

// OnClick sets the UI-thread callback for mouse and keyboard activation.
func (b *ButtonBuilder) OnClick(fn func()) *ButtonBuilder {
	b.spec.onClick = fn
	return b
}

// Build snapshots the button configuration.
func (b *ButtonBuilder) Build() (Node, error) {
	if b == nil {
		return Node{}, errors.New("nil button")
	}
	return Node{ID: b.id, Spec: b.spec}, nil
}

func (s buttonSpec) nativeWidget(p painters, _ []widget.Widget) widget.Widget {
	options := []button.Option{
		button.TextOpt(s.text), button.VariantOpt(s.variant), button.Disabled(s.disabled),
		button.OnClick(s.onClick), button.PainterOpt(buttonAppearance{controlPainter{p}, s.explicit, s.destructive}),
	}
	if !s.disabled && s.enabledWhen != nil {
		options = append(options, button.DisabledReadonlySignal(invertedBool{s.enabledWhen}))
	}
	if s.small {
		options = append(options, button.SizeOpt(button.Small))
	}
	if s.textValue != nil {
		options = append(options, button.TextReadonlySignal(s.textValue))
	}
	return button.New(options...)
}

// Invert on subscription so the binding is released by the button's lifecycle.
type invertedBool struct{ state.ReadonlySignal[bool] }

func (s invertedBool) Get() bool { return !s.ReadonlySignal.Get() }

func (s invertedBool) Subscribe(ctx context.Context, fn func(bool)) state.Unsubscribe {
	return s.ReadonlySignal.Subscribe(ctx, func(enabled bool) { fn(!enabled) })
}

func (s invertedBool) SubscribeForever(fn func(bool)) state.Unsubscribe {
	return s.Subscribe(context.Background(), fn)
}

// TextFieldBuilder configures a single-line text field.
type TextFieldBuilder struct {
	id   string
	spec textFieldSpec
}

type textFieldSpec struct {
	label, placeholder string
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

func (s textFieldSpec) nativeWidget(p painters, _ []widget.Widget) widget.Widget {
	var appearanceView *appearanceField
	options := []textfield.Option{
		textfield.A11yLabel(s.label), textfield.Placeholder(s.placeholder), textfield.ValueSignal(s.value),
		textfield.InputTypeOpt(s.inputType), textfield.PainterOpt(controlPainter{p}), textfield.MaxLength(s.maxLength),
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
	if p.live != nil || p.current().tokens.Profile == Windows11 {
		appearanceView = &appearanceField{Pane: Slot(field), field: field, appearance: AppearanceContext{p}}
		content = appearanceView
	}
	if !s.hideLabel && s.label != "" {
		content = primitives.VBox(primitives.Text(s.label), content).Gap(4).CrossAlign(primitives.CrossAxisStretch)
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
}

func (f *appearanceField) Layout(ctx widget.Context, limits geometry.Constraints) geometry.Size {
	style := f.appearance.Snapshot()
	if style.Profile != Windows11 {
		return f.Pane.Layout(ctx, limits)
	}
	f.hasError = f.field.HasError()
	var errorHeight float32
	if f.hasError {
		errorHeight = style.BodySize + 6
	}
	fieldLimits := limits
	fieldLimits.MinHeight = 0
	size := f.Pane.Layout(ctx, fieldLimits.TightenHeight(style.ControlHeight))
	size = limits.Constrain(geometry.Sz(size.Width, size.Height+errorHeight))
	f.SetBounds(geometry.FromPointSize(f.Bounds().Min, size))
	return size
}
