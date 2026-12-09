package yui

import (
	"context"
	"errors"

	"github.com/gogpu/ui/core/button"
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
