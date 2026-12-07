package yui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogpu/ui/widget"
)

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
