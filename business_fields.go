package yui

import (
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strconv"
	"strings"

	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/widget"
)

// Field describes a labeled form input and its host-owned validation and reset.
type Field struct {
	ID, Label string
	Input     Component
	Required  bool
	Validate  func() error
	Reset     func()
	Focus     func()
}

// FormField displays a label, a native input and its current validation message.
func FormField(field Field, problem Value[string]) Component {
	label := field.Label
	if field.Required {
		label += " (required)"
	}
	return Column().Gap(4).Children(Text(label).Bold(), field.Input, BoundLabel(problem))
}

// FieldIssue identifies a field with a validation message.
type FieldIssue struct{ ID, Label, Message string }

// ValidationSummary displays validation messages and can focus the associated field.
func ValidationSummary(issues Value[[]FieldIssue], onSelect func(string)) Component {
	return changingContent(issues, func(items []FieldIssue) Component {
		if len(items) == 0 {
			return Column()
		}
		content := []Component{Text("Check these fields").Bold()}
		for _, issue := range items {
			message := issue.Message
			if issue.Label != "" {
				message = issue.Label + ": " + message
			}
			if onSelect == nil {
				content = append(content, Text(message))
				continue
			}
			content = append(content, Button(message).TextOnly().OnClick(func() { onSelect(issue.ID) }))
		}
		return Column().Gap(4).Children(content...)
	})
}

// Form validates fields before calling submit. Field validators enforce required
// rules for their input types, and the host remains responsible for typed values.
func Form(fields []Field, submit func() error, onReset func()) Component {
	fields = slices.Clone(fields)
	issues := NewValue([]FieldIssue(nil))
	status := NewValue("")
	problems := make([]Value[string], len(fields))
	var ctx widget.Context
	for i := range fields {
		field := &fields[i]
		if input, ok := field.Input.(*TextFieldBuilder); ok && field.Focus == nil {
			copy := *input
			handle := copy.spec.focus
			if handle == nil {
				handle = &FocusHandle{}
			}
			copy.FocusWith(handle)
			field.Input = &copy
			field.Focus = func() {
				if ctx != nil && handle.target != nil && handle.target.IsMounted() {
					ctx.RequestFocus(handle.target)
				}
			}
		}
	}
	focus := func(id string) {
		for _, field := range fields {
			if field.ID == id && field.Focus != nil {
				field.Focus()
				return
			}
		}
	}
	content := []Component{ValidationSummary(issues, focus)}
	for i, field := range fields {
		problems[i] = NewValue("")
		content = append(content, FormField(field, problems[i]))
	}
	validate := func() {
		status.Set("")
		var invalid []FieldIssue
		for i, field := range fields {
			message := ""
			if err := field.validationError(); err != nil {
				message = err.Error()
				invalid = append(invalid, FieldIssue{field.ID, field.Label, message})
			}
			problems[i].Set(message)
		}
		issues.Set(invalid)
		if len(invalid) != 0 {
			focus(invalid[0].ID)
			return
		}
		if submit != nil {
			if err := submit(); err != nil {
				status.Set(err.Error())
			}
		}
	}
	reset := func() {
		for i, field := range fields {
			if field.Reset != nil {
				field.Reset()
			}
			problems[i].Set("")
		}
		if onReset != nil {
			onReset()
		}
		issues.Set(nil)
		status.Set("")
	}
	body := Column().Gap(10).Children(append(content, BoundLabel(status), Row().Gap(8).Children(
		Button("Submit").Primary().OnClick(validate), Button("Reset").Secondary().OnClick(reset)))...)
	return composition{[]Component{body}, func(_ painters, children []widget.Widget) widget.Widget {
		return &mountedPane{Pane: Slot(children[0]), watch: func(_ *Pane, mounted widget.Context) widget.Unbinder {
			ctx = mounted
			return unsubscribeBinding(func() { ctx = nil })
		}}
	}}
}

func (f Field) validationError() error {
	if input, ok := f.Input.(*TextFieldBuilder); ok {
		if f.Required && (input.spec.value == nil || strings.TrimSpace(input.spec.value.Get()) == "") {
			return errors.New("enter a value")
		}
		if err := input.ValidationError(); err != nil {
			return err
		}
	}
	if f.Validate != nil {
		return f.Validate()
	}
	return nil
}

// IntegerField edits a signed integer within the inclusive range.
func IntegerField(label string, value Value[int], minimum, maximum int, onChange func(int)) *TextFieldBuilder {
	return typedField(label, value, strconv.Itoa, func(text string) (int, error) {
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

// Decimal is an exact base-ten number. Its zero value represents zero.
type Decimal struct{ digits string }

// ParseDecimal parses an optional sign, ASCII digits and an optional decimal
// point. It preserves fractional precision and never converts to floating point.
func ParseDecimal(text string) (Decimal, error) {
	text = strings.TrimSpace(text)
	unsigned := text
	if strings.HasPrefix(unsigned, "-") || strings.HasPrefix(unsigned, "+") {
		unsigned = unsigned[1:]
	}
	whole, fraction, point := strings.Cut(unsigned, ".")
	if whole == "" && fraction == "" {
		return Decimal{}, errors.New("enter a decimal number")
	}
	for _, part := range []string{whole, fraction} {
		for _, char := range part {
			if char < '0' || char > '9' {
				return Decimal{}, errors.New("enter a decimal number")
			}
		}
	}
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	if strings.HasPrefix(text, "-") && (whole != "0" || strings.Trim(fraction, "0") != "") {
		whole = "-" + whole
	}
	if point && fraction != "" {
		whole += "." + fraction
	}
	return Decimal{digits: whole}, nil
}

// String returns the decimal with a dot separator.
func (d Decimal) String() string {
	if d.digits == "" {
		return "0"
	}
	return d.digits
}

func localizedDecimal(separator rune) (func(Decimal) string, func(string) (Decimal, error)) {
	if separator != ',' {
		separator = '.'
	}
	return func(d Decimal) string { return strings.ReplaceAll(d.String(), ".", string(separator)) }, func(text string) (Decimal, error) {
		if separator == ',' {
			if strings.Contains(text, ".") {
				return Decimal{}, errors.New("use a comma as the decimal separator")
			}
			text = strings.ReplaceAll(text, ",", ".")
		}
		return ParseDecimal(text)
	}
}

// DecimalField edits an exact decimal using a dot or comma decimal separator.
func DecimalField(label string, value Value[Decimal], separator rune, onChange func(Decimal)) *TextFieldBuilder {
	format, parse := localizedDecimal(separator)
	return typedField(label, value, format, parse, onChange)
}

// CurrencyField edits an exact amount and a separate ISO currency code.
func CurrencyField(label string, amount Value[Decimal], currency Value[string], codes []string, separator rune, onChange func(Decimal, string)) Component {
	labels := make([]RadioOption, len(codes))
	for i, code := range codes {
		labels[i] = RadioOption{ID: code, Label: code}
	}
	report := func() {
		if onChange != nil {
			onChange(amount.Get(), currency.Get())
		}
	}
	return Column().Gap(6).Children(DecimalField(label, amount, separator, func(Decimal) { report() }),
		choiceDropdown("Currency", labels, currency, func(string) { report() }))
}

// PercentageField edits percentage points. For example, 25.5 means 25.5%.
func PercentageField(label string, value Value[Decimal], separator rune, onChange func(Decimal)) *TextFieldBuilder {
	return DecimalField(label+" (%)", value, separator, onChange)
}

// PasswordField masks the secret and delegates storage to its bound value.
func PasswordField(label string, secret Value[string], onChange func(string)) *TextFieldBuilder {
	field := TextField(label).Bind(secret).OnChange(onChange)
	field.spec.inputType = textfield.TypePassword
	return field
}

// EmailField publishes valid mailbox addresses and accepts an empty optional value.
func EmailField(label string, value Value[string], onChange func(string)) *TextFieldBuilder {
	field := typedField(label, value, func(s string) string { return s }, func(text string) (string, error) {
		text = strings.TrimSpace(text)
		if text == "" {
			return "", nil
		}
		address, err := mail.ParseAddress(text)
		if err != nil || address.Address != text {
			return "", errors.New("enter an email address")
		}
		return text, nil
	}, onChange)
	field.spec.inputType = textfield.TypeEmail
	return field
}

func typedField[T comparable](label string, value Value[T], format func(T) string, parse func(string) (T, error), onChange func(T)) *TextFieldBuilder {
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
