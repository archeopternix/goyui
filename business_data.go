package yui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gogpu/ui/state"
)

// EditColumn describes a table column and an optional typed cell parser.
// Parse returns an updated row and must leave the input row unchanged.
type EditColumn[T any] struct {
	TableColumn
	Format func(T) string
	Parse  func(row T, input string) (T, error)
}

// EditableDataTable renders virtual rows and commits edits through a host
// callback. Cancel discards the draft, and a failed commit keeps it open.
func EditableDataTable[T any](label string, columns []EditColumn[T], rows state.ReadonlySignal[[]T], rowID func(T) string,
	selected Value[int], commit func(id string, updated T) error, onSort func(string, bool)) Component {
	columns = slices.Clone(columns)
	headers := make([]TableColumn, 0, len(columns))
	for _, column := range columns {
		headers = append(headers, column.TableColumn)
	}
	editor := NewRegion(nil)
	status := NewValue("")
	count := mappedSignal[[]T, int]{rows, func(values []T) int { return len(values) }}
	content := DataTable(label, headers, count, selected, func(i int, id string) string {
		visible := rows.Get()
		if i < 0 || i >= len(visible) {
			return ""
		}
		for _, c := range columns {
			if c.ID == id && c.Format != nil {
				return c.Format(visible[i])
			}
		}
		return ""
	}, nil, onSort)
	edit := func() {
		visible := rows.Get()
		i := selected.Get()
		if i < 0 || i >= len(visible) {
			status.Set("Select a row to edit")
			return
		}
		original := visible[i]
		id := rowID(original)
		var entries []Component
		for _, column := range columns {
			if column.Parse == nil || column.Format == nil {
				continue
			}
			entries = append(entries, Button(column.Title).Secondary().Small().OnClick(func() {
				before := column.Format(original)
				draft := NewValue(before)
				status.Set("")
				_ = editor.Replace(Column().Gap(8).Children(TextField(column.Title).Bind(draft),
					Row().Gap(8).Children(Button("Commit").Primary().OnClick(func() {
						current := rows.Get()
						row := slices.IndexFunc(current, func(value T) bool { return rowID(value) == id })
						if row < 0 || column.Format(current[row]) != before {
							status.Set("The cell changed. Reopen it to edit.")
							return
						}
						next, err := column.Parse(current[row], draft.Get())
						if err == nil {
							err = commit(id, next)
						}
						if err != nil {
							status.Set(err.Error())
							return
						}
						status.Set("")
						_ = editor.Replace(nil)
					}), Button("Cancel").Secondary().OnClick(func() { status.Set(""); _ = editor.Replace(nil) }))))
			}))
		}
		status.Set("")
		if len(entries) == 0 {
			status.Set("This row has no editable columns")
			return
		}
		_ = editor.Replace(Column().Gap(6).Children(Text("Choose a column to edit"), Row().Gap(6).Children(entries...),
			Button("Cancel").TextOnly().OnClick(func() { _ = editor.Replace(nil) })))
	}
	return Column().Gap(8).Children(Box(BoxStyle{Height: 240, Align: Stretch}, content),
		Button("Edit selected row").Secondary().Small().Disabled(rowID == nil || commit == nil).OnClick(edit), editor, BoundLabel(status))
}

// Address contains postal address fields. Country uses the host's stable country code.
type Address struct {
	Recipient, Line1, Line2, Locality, Region, PostalCode, Country string
}

// AddressForm edits an address using host-provided country choices and optional
// country-specific validation. It does not call an address verification service.
func AddressForm(label string, value Value[Address], countries []RadioOption, validate func(Address) error,
	onChange func(Address), submit func(Address) error) Component {
	initial := value.Get()
	recipient, line1, line2 := NewValue(initial.Recipient), NewValue(initial.Line1), NewValue(initial.Line2)
	city, region, postal, country := NewValue(initial.Locality), NewValue(initial.Region), NewValue(initial.PostalCode), NewValue(initial.Country)
	var publishing bool
	change := func() {
		next := Address{recipient.Get(), line1.Get(), line2.Get(), city.Get(), region.Get(), postal.Get(), country.Get()}
		if next == value.Get() {
			return
		}
		publishing = true
		value.Set(next)
		publishing = false
		if onChange != nil {
			onChange(next)
		}
	}
	field := func(id, label string, v Value[string], required bool) Field {
		return Field{ID: id, Label: label, Input: TextField(label).HideLabel().Bind(v).OnChange(func(string) { change() }), Required: required,
			Validate: func() error {
				if required && strings.TrimSpace(v.Get()) == "" {
					return fmt.Errorf("enter %s", strings.ToLower(label))
				}
				return nil
			}}
	}
	fields := []Field{field("recipient", "Recipient", recipient, false), field("line1", "Street address", line1, true),
		field("line2", "Address line 2", line2, false), field("locality", "City or locality", city, false),
		field("region", "State, province or region", region, false), field("postal", "Postal code", postal, false)}
	if len(countries) > 0 {
		fields = append(fields, Field{ID: "country", Label: "Country", Input: choiceDropdown("Country", countries, country, func(string) { change() })})
	} else {
		fields = append(fields, field("country", "Country", country, false))
	}
	form := Form(fields, func() error {
		current := value.Get()
		if validate != nil {
			if err := validate(current); err != nil {
				return err
			}
		}
		if submit != nil {
			return submit(current)
		}
		return nil
	}, func() {
		value.Set(initial)
		if onChange != nil {
			onChange(initial)
		}
	})
	return Column().Gap(8).Children(Text(label).Bold(), observeComponent(form, value, func(next Address) {
		if publishing {
			return
		}
		recipient.Set(next.Recipient)
		line1.Set(next.Line1)
		line2.Set(next.Line2)
		city.Set(next.Locality)
		region.Set(next.Region)
		postal.Set(next.PostalCode)
		country.Set(next.Country)
	}))
}
