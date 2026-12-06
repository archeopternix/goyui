package yui

import "github.com/gogpu/ui/widget"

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
