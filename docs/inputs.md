## Inputs

Input widgets from the GoYUI root package (`github.com/archeopternix/goyui`). Most are thin wrappers around GoGPU/UI controls. Go has no class inheritance, so each entry states what the widget is built on.

### Button

Description: A push button built on the GoGPU/UI `core/button` widget. It is created with `Button(text)`, returning a `*ButtonBuilder`, and styled with variant methods such as `Primary()` or `Secondary()`. Activation by mouse or keyboard runs the `OnClick` callback on the UI thread. Use `EnabledWhen` to bind enabled state to a value.

Public API:
- `Button(text string) *ButtonBuilder` Creates a button with the given label.
- `(*ButtonBuilder) ID(id string) *ButtonBuilder` Sets a unique ID within the window.
- `(*ButtonBuilder) Primary() *ButtonBuilder` Gives the button a filled appearance.
- `(*ButtonBuilder) Destructive() *ButtonBuilder` Gives a potentially destructive action the theme's error color.
- `(*ButtonBuilder) Secondary() *ButtonBuilder` Gives the button an outlined appearance.
- `(*ButtonBuilder) TextOnly() *ButtonBuilder` Removes the background.
- `(*ButtonBuilder) Tonal() *ButtonBuilder` Gives the button a secondary filled appearance.
- `(*ButtonBuilder) Small() *ButtonBuilder` Selects the compact size.
- `(*ButtonBuilder) BindText(text state.ReadonlySignal[string]) *ButtonBuilder` Binds the label to a signal.
- `(*ButtonBuilder) Disabled(disabled bool) *ButtonBuilder` Sets the button permanently disabled or enabled.
- `(*ButtonBuilder) EnabledWhen(value yui.Value[bool]) *ButtonBuilder` Binds enabled state to a value.
- `(*ButtonBuilder) EnabledWhenReadonly(value state.ReadonlySignal[bool]) *ButtonBuilder` Binds enabled state to a read-only signal.
- `(*ButtonBuilder) OnClick(fn func()) *ButtonBuilder` Sets the callback for mouse and keyboard activation.
- `(*ButtonBuilder) Build() (Node, error)` Snapshots the button configuration.

Callbacks:
- `fn func()`

Example: [examples/inputs/button/main.go](../examples/inputs/button/main.go)

### Checkbox

Description: A labelled toggle built on the GoGPU/UI `core/checkbox` widget. Its checked state is two-way bound to a value. `CheckboxWith` adds disabled, indeterminate, and change-callback options.

Public API:
- `Checkbox(label string, checked yui.Value[bool]) yui.Component` Creates a checkbox.
- `CheckboxWith(label string, checked yui.Value[bool], config CheckboxOptions) yui.Component` Creates a checkbox with explicit options.
- `CheckboxOptions` (struct) `Disabled, Indeterminate bool`, `EnabledWhen state.ReadonlySignal[bool]`, `OnChange func(bool)`.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `CheckboxOptions.OnChange func(bool)`

Example: [examples/inputs/checkbox/main.go](../examples/inputs/checkbox/main.go)

### Dropdown

Description: A dropdown list built on the GoGPU/UI `core/dropdown` widget. The selection is a zero-based index bound to a value. Items are plain labels, so use Radio or MultiSelect when stable IDs are needed.

Public API:
- `Dropdown(placeholder string, items []string, selected yui.Value[int]) yui.Component` Creates the dropdown.
- `DropdownWith(placeholder, hint string, items []string, selected yui.Value[int], onChange func(int, string)) yui.Component` Creates the dropdown with an accessibility hint and a change callback that receives the index and label.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(int, string)`

Example: [examples/inputs/dropdown/main.go](../examples/inputs/dropdown/main.go)

### Integer field

Description: A text field that accepts a whole number within an inclusive range. Invalid text is kept as a draft and the bound value is not changed. It returns a `*yui.TextFieldBuilder`, so the text-field methods can be chained.

Public API:
- `IntegerField(label string, value yui.Value[int], minimum, maximum int, onChange func(int)) *TextFieldBuilder` Creates the field.

Callbacks:
- `onChange func(int)`

Example: [examples/inputs/integer-field/main.go](../examples/inputs/integer-field/main.go)

### Radio

Description: A horizontal group of radio buttons built on the GoGPU/UI `core/radio` widget. Each option has a stable ID and a visible label. The selected ID is bound two-way to a string value.

Public API:
- `Radio(label string, options []RadioOption, selected yui.Value[string], onChange func(string)) yui.Component` Creates the group. The label is used for accessibility.
- `RadioOption` (struct) `ID, Label string` An option with a stable ID and visible label.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(string)`

Example: [examples/inputs/radio/main.go](../examples/inputs/radio/main.go)

### Slider

Description: A horizontal slider built on the GoGPU/UI `core/slider` widget. The value stays within the given range and snaps to `step`. A tracking wrapper keeps drag gestures stable while the pointer is captured.

Public API:
- `Slider(hint string, minValue, maxValue, step float32, value yui.Value[float32], onChange func(float32)) yui.Component` Creates the slider. `hint` is used for accessibility.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(float32)`

Example: [examples/inputs/slider/main.go](../examples/inputs/slider/main.go)

### Text area

Description: A multiline editor that preserves explicit line breaks and scrolls long lines horizontally. It is a custom widget built on the GoGPU/UI widget base, because the pinned text field only handles one line. `TextArea` is editable and two-way bound. `ReadOnlyTextArea` supports selecting and copying. It is used for notes, logs, and previews.

Public API:
- `TextArea(label string, value yui.Value[string]) yui.Component` Creates an editable text area.
- `ReadOnlyTextArea(label string, value yui.ReadonlyValue[string]) yui.Component` Creates a selectable, read-only text area.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/inputs/text-area/main.go](../examples/inputs/text-area/main.go)

### Text field

Description: A single-line text input built on the GoGPU/UI `core/textfield` widget. `TextField(label)` returns a `*TextFieldBuilder`, and its methods configure binding, validation, masking, and focus. `TypedTextField` converts between a typed value and text, keeping invalid text as a draft until it parses. Text fields are the basis for the Business, Media, and Search widgets.

Public API:
- `TextField(label string) *TextFieldBuilder` Creates a text field with a visible and accessible label.
- `TypedTextField[T comparable](label string, value yui.Value[T], format func(T) string, parse func(string) (T, error), onChange func(T)) *TextFieldBuilder` Creates a field bound to a typed value. Valid edits update the value, and invalid text stays as a draft.
- `(*TextFieldBuilder) ID(id string) *TextFieldBuilder` Sets a unique ID within the window.
- `(*TextFieldBuilder) Bind(value yui.Value[string]) *TextFieldBuilder` Shares the text in both directions with the value.
- `(*TextFieldBuilder) Placeholder(text string) *TextFieldBuilder` Sets the hint shown when the field is empty.
- `(*TextFieldBuilder) MaxLength(chars int) *TextFieldBuilder` Sets the maximum character count. Zero means unlimited.
- `(*TextFieldBuilder) DisabledWhen(fn func() bool) *TextFieldBuilder` Evaluates `fn` on the UI thread to decide whether editing is disabled.
- `(*TextFieldBuilder) FocusWith(handle *FocusHandle) *TextFieldBuilder` Associates a focus handle with the field.
- `(*TextFieldBuilder) FocusHandle() *FocusHandle` Returns the existing focus handle or creates one for the field.
- `(*TextFieldBuilder) HasText() bool` Reports whether the bound text contains non-whitespace input.
- `(*TextFieldBuilder) SetText(text string)` Sets the bound text without calling `OnChange`.
- `(*TextFieldBuilder) Masked() *TextFieldBuilder` Hides the characters on screen and in accessibility values.
- `(*TextFieldBuilder) EmailInput() *TextFieldBuilder` Uses the native email input type.
- `(*TextFieldBuilder) HideLabel() *TextFieldBuilder` Keeps the accessible label and hides the visible label text.
- `(*TextFieldBuilder) OnChange(fn func(string)) *TextFieldBuilder` Sets the callback for edits.
- `(*TextFieldBuilder) OnSubmit(fn func(string)) *TextFieldBuilder` Sets the callback for valid submissions, such as pressing Enter.
- `(*TextFieldBuilder) Validate(fn func(string) string) *TextFieldBuilder` Sets a validator that returns an empty string for valid input, or a message otherwise.
- `(*TextFieldBuilder) ValidationError() error` Returns the current validation result for the bound text.
- `(*TextFieldBuilder) Build() (Node, error)` Snapshots the field configuration.
- `FocusHandle` (struct) Targets a mounted text field without exposing the native widget. `(*FocusHandle) Focus(app *yui.App)` requests keyboard focus on the UI thread, and `FocusIn(ctx widget.Context)` focuses it using the current context.

Callbacks:
- `format func(T) string`
- `parse func(string) (T, error)`
- `onChange func(T)`
- `fn func() bool`
- `fn func(string)`
- `fn func(string) string`

Example: [examples/inputs/text-field/main.go](../examples/inputs/text-field/main.go)
