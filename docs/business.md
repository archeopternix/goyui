## Business

Package `github.com/archeopternix/goyui/business`. Registered with `business.Register(registry)`. Go has no class inheritance, so each entry states what the widget is built on: the `yui.Component` it returns and the GoYUI or GoGPU/UI controls it composes.

### Form

Description: A validated form container that returns a `yui.Component`. It is composed of a `yui.Column` holding a validation summary, one form field per `Field`, and Submit and Reset buttons. On Submit, every field's required rule and `Validate` function run. Invalid fields are listed, the first one receives focus, and `submit` is called only when all fields are valid. An error returned by `submit` is shown below the buttons. Reset calls each field's `Reset`, clears all messages, and then calls `reset`. Use it when the host owns the values and wants one place for validation.

Public API:
- `Form(fields []Field, submit func() error, reset func()) yui.Component` Creates the form. `submit` runs only after validation succeeds.
- `Field` (struct) `ID, Label string`, `Input yui.Component`, `Required bool`, `Validate func() error`, `Reset func()`, `Focus func()` Describes one input. `ID` identifies the field in validation summaries. If `Focus` is nil and `Input` is a text field, focus is wired automatically.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `submit func() error`
- `reset func()`
- `Field.Validate func() error`
- `Field.Reset func()`
- `Field.Focus func()`

Example: [examples/business/form/main.go](../examples/business/form/main.go)

### Form field

Description: A labelled input with a validation message slot. It returns a `yui.Component` built from a `yui.Column`, a bold label (" (required)" is appended when `Required` is true), the input, and a bound message label. Use it when you lay out a form manually instead of using Form.

Public API:
- `FormField(field Field, problem yui.Value[string]) yui.Component` Renders the field. `problem` holds the message shown under the input; an empty string shows nothing.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/business/form-field/main.go](../examples/business/form-field/main.go)

### Validation summary

Description: A list of validation issues shown above a form. With no issues it renders nothing. Each message is a text-only button. When `onSelect` is set, clicking a message calls `onSelect(id)`, so the host can move focus to that field. Built from a dynamic region that updates when the bound list changes.

Public API:
- `ValidationSummary(issues yui.Value[[]FieldIssue], onSelect func(string)) yui.Component` Displays the issues.
- `FieldIssue` (struct) `ID, Label, Message string` One validation issue. `Label` is prefixed to `Message` when set.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSelect func(string)`

Example: [examples/business/validation-summary/main.go](../examples/business/validation-summary/main.go)

### Decimal field

Description: An editable exact base-ten number. It returns a `*yui.TextFieldBuilder`, so the text-field methods (`Placeholder`, `MaxLength`, `DisabledWhen`, `Validate`, `OnSubmit` and others) can be chained. Invalid text stays in the field as a draft, and the bound value is not changed until the text parses. The separator is `.` or `,`; with `,` selected, a dot is rejected. Values are stored as `Decimal`, never as floating point.

Public API:
- `DecimalField(label string, value yui.Value[Decimal], separator rune, onChange func(Decimal)) *yui.TextFieldBuilder` Creates the field. Any separator other than `,` is treated as `.`.
- `ParseDecimal(text string) (Decimal, error)` Parses an optional sign, ASCII digits, and an optional decimal point.
- `(Decimal) String() string` Returns the value with a dot separator. The zero value returns `0`.

Callbacks:
- `onChange func(Decimal)`

Example: [examples/business/decimal-field/main.go](../examples/business/decimal-field/main.go)

### Currency field

Description: An exact amount with a separate ISO currency code. It is composed of a `yui.Column` containing a Decimal field and a dropdown labelled "Currency" populated from `codes`. Changing either control calls `onChange(amount, currency)`. The host supplies the list of allowed codes.

Public API:
- `CurrencyField(label string, amount yui.Value[Decimal], currency yui.Value[string], codes []string, separator rune, onChange func(Decimal, string)) yui.Component` Creates the field.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(Decimal, string)`

Example: [examples/business/currency-field/main.go](../examples/business/currency-field/main.go)

### Percentage field

Description: A Decimal field for percentage points, where 25 means 25 %. It returns a `*yui.TextFieldBuilder` and appends " (%)" to the label. The widget does not multiply or divide; conversion is the host's job.

Public API:
- `PercentageField(label string, value yui.Value[Decimal], separator rune, onChange func(Decimal)) *yui.TextFieldBuilder` Creates the field.

Callbacks:
- `onChange func(Decimal)`

Example: [examples/business/percentage-field/main.go](../examples/business/percentage-field/main.go)

### Password field

Description: A masked text field for secrets. It returns a `*yui.TextFieldBuilder` in masked mode, so characters are hidden on screen and in accessibility values. The host owns storage, and secret values must be kept out of logs.

Public API:
- `PasswordField(label string, secret yui.Value[string], onChange func(string)) *yui.TextFieldBuilder` Creates the field.

Callbacks:
- `onChange func(string)`

Example: [examples/business/password-field/main.go](../examples/business/password-field/main.go)

### Email field

Description: A text field for mailbox addresses that uses the native email input type. An empty value is accepted because the field is optional. Non-empty text must parse as a single address with `net/mail` and must match the parsed address exactly, so display names are rejected. Only the syntax is checked, not whether the mailbox exists. The bound value is updated only when the text is valid.

Public API:
- `EmailField(label string, value yui.Value[string], onChange func(string)) *yui.TextFieldBuilder` Creates the field.

Callbacks:
- `onChange func(string)`

Example: [examples/business/email-field/main.go](../examples/business/email-field/main.go)

### Date field

Description: An editor for a Gregorian calendar date with no time or time zone. Users can type `YYYY-MM-DD`, open a month calendar with "Choose date", or press "Clear date". An empty date means unset. Invalid text is kept as a draft with an error message. Built from a typed text field and a calendar region that opens below it.

Public API:
- `DateField(label string, value yui.Value[Date], onChange func(Date)) yui.Component` Creates the field.
- `ParseDate(text string) (Date, error)` Parses `YYYY-MM-DD`. Empty input returns the unset date.
- `(Date) String() string` Returns the ISO date, or an empty string when unset.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(Date)`

Example: [examples/business/date-field/main.go](../examples/business/date-field/main.go)

### Date range field

Description: Two date-only fields, start and end, in a two-column grid with ordering validation. Either bound can be empty to mean an open bound. A start after the end is rejected with an error, and the bound value does not change. `DateRange` is inclusive.

Public API:
- `DateRangeField(label string, value yui.Value[DateRange], onChange func(DateRange)) yui.Component` Creates the field.
- `DateRange` (struct) `Start, End Date` An inclusive range of calendar dates. A zero bound is open.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(DateRange)`

Example: [examples/business/date-range-field/main.go](../examples/business/date-range-field/main.go)

### Multi-select

Description: A list of checkboxes bound to a set of stable option IDs. It is composed of a bold label and one checkbox per option. Toggling an option updates the bound slice and calls `onChange` with a copy. Use it when several choices are allowed; use Dropdown or Radio for a single choice.

Public API:
- `MultiSelect(label string, options []yui.RadioOption, selected yui.Value[[]string], onChange func([]string)) yui.Component` Creates the control. `selected` holds option IDs.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func([]string)`

Example: [examples/business/multi-select/main.go](../examples/business/multi-select/main.go)

### Auto-complete

Description: A text search that shows matching options while the user types and selects one by stable ID. Queries are debounced by 180 ms. Each search runs on a worker with a context that is cancelled when a newer query supersedes it or when the widget unmounts, so the host search must honor the context. At most 25 results are shown. Selecting a result clears the query and calls `onSelect`. Unlike Lookup field, it has no clear action.

Public API:
- `AutoComplete(app *yui.App, ctx context.Context, label string, query yui.Value[string], selected yui.Value[yui.RadioOption], search ChoiceSearch, onSelect func(yui.RadioOption)) yui.Component` Creates the field. `ctx` bounds the widget's lifetime.
- `ChoiceSearch` (type) `func(context.Context, string) ([]yui.RadioOption, error)` The host's search function. It returns labelled options with stable IDs.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSelect func(yui.RadioOption)`

Example: [examples/business/auto-complete/main.go](../examples/business/auto-complete/main.go)

### Lookup field

Description: The same behavior as Auto-complete, plus a "Clear selection" action. It shows the label of the current selection and reports an empty `RadioOption` when cleared. Use it for single-record references such as a customer or product.

Public API:
- `LookupField(app *yui.App, ctx context.Context, label string, query yui.Value[string], selected yui.Value[yui.RadioOption], search ChoiceSearch, onSelect func(yui.RadioOption)) yui.Component` Creates the field. Parameters match AutoComplete.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSelect func(yui.RadioOption)`

Example: [examples/business/lookup-field/main.go](../examples/business/lookup-field/main.go)

### Editable data table

Description: A virtual table of typed rows with cell editing. It is built on `yui.DataTable`. Below the table, "Edit selected row" opens a column chooser and then a draft editor for the chosen cell. Commit calls the host's `commit(id, updated)`. If the cell changed in the meantime, or the commit fails, the draft stays open with a message. Cancel discards the draft. Columns without both `Format` and `Parse` cannot be edited.

Public API:
- `EditableDataTable[T any](label string, columns []EditColumn[T], rows yui.ReadonlyValue[[]T], rowID func(T) string, selected yui.Value[int], commit func(id string, updated T) error, onSort func(string, bool)) yui.Component` Creates the table. The edit action is disabled when `rowID` or `commit` is nil.
- `EditColumn[T]` (struct) Embeds `yui.TableColumn` and adds `Format func(T) string` and `Parse func(row T, input string) (T, error)`. `Parse` must return an updated copy and must not modify the input row.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `rowID func(T) string`
- `commit func(id string, updated T) error`
- `onSort func(string, bool)`
- `EditColumn[T].Format func(T) string`
- `EditColumn[T].Parse func(row T, input string) (T, error)`

Example: [examples/business/editable-data-table/main.go](../examples/business/editable-data-table/main.go)

### Filter bar

Description: A horizontal row that hosts filter controls, with Apply and Reset buttons. The controls take up the free space on the left. Apply publishes `criteria.Get()` through `onChange`. Reset sets criteria to `defaults` and publishes them. The controls must write their values into the `criteria` value themselves. Built on `yui.Row`.

Public API:
- `FilterBar[T any](controls yui.Component, criteria yui.Value[T], defaults T, onChange func(T)) yui.Component` Creates the bar.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(T)`

Example: [examples/business/filter-bar/main.go](../examples/business/filter-bar/main.go)

### Master detail

Description: A split view with a list of items on the left and a detail panel on the right. The selection is tracked by ID. Choosing a list item calls `onSelect(id)` and shows `detail(id)`. Built on `yui.List` inside `yui.Split`, with minimum widths of 130 and 180 px and an initial 35 % split. When nothing is selected, it shows "Select an item".

Public API:
- `MasterDetail(options yui.ReadonlyValue[[]yui.RadioOption], selected yui.Value[string], detail func(string) yui.Component, onSelect func(string)) yui.Component` Creates the view.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `detail func(string) yui.Component`
- `onSelect func(string)`

Example: [examples/business/master-detail/main.go](../examples/business/master-detail/main.go)

### Pagination

Description: Previous and Next buttons with a "Page X of Y" label. Page numbers are one-based. A count of 0 shows "No pages" and disables both buttons. The page value is clamped whenever `page` or `count` changes. `onChange` fires only for user navigation, not for programmatic changes. Built on `yui.Row`.

Public API:
- `Pagination(page yui.Value[int], count yui.ReadonlyValue[int], onChange func(int)) yui.Component` Creates the control. `count` is the total number of pages.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(int)`

Example: [examples/business/pagination/main.go](../examples/business/pagination/main.go)

### Address form

Description: An editor for a postal address with recipient, street, second line, city or locality, region, postal code, and country. When `countries` is given, the country is a dropdown; otherwise it is a text field. It is built on Form, and the address value stays synchronized with the fields. Only "Street address" is required by default. The widget does not call an address verification service; the host supplies the country list and any local validation.

Public API:
- `AddressForm(label string, value yui.Value[Address], countries []yui.RadioOption, validate func(Address) error, onChange func(Address), submit func(Address) error) yui.Component` Creates the form. `validate` runs before `submit`.
- `Address` (struct) `Recipient, Line1, Line2, Locality, Region, PostalCode, Country string` The postal address. `Country` is the host's stable country code.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `validate func(Address) error`
- `onChange func(Address)`
- `submit func(Address) error`

Example: [examples/business/address-form/main.go](../examples/business/address-form/main.go)

### Kanban board

Description: A board with one column per status and the cards shown as buttons inside each column. A card can be dragged to another column, or it can be moved by selecting the card, choosing a destination in the dropdown, and pressing Move. The host approves each move through `move`, and the widget does not change card data itself. If the host returns an error, it is shown as a status message. Built on `yui.Grid` of scrollable panels with drag gesture recognizers.

Public API:
- `KanbanBoard(columns []yui.RadioOption, cards yui.ReadonlyValue[[]KanbanCard], move func(cardID, columnID string) error) yui.Component` Creates the board. `move` is called only when the destination differs from the card's current column.
- `KanbanCard` (struct) `ID, Title, ColumnID string` A card and its current column.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `move func(cardID, columnID string) error`

Example: [examples/business/kanban-board/main.go](../examples/business/kanban-board/main.go)
