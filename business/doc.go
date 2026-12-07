// Package business provides typed forms, inputs, and data workflows for GoYUI.
//
// Bind input to typed values. Invalid edits remain in the draft and can be
// reported when a form is submitted. The host supplies domain validation, data
// persistence, and callbacks for actions such as committing a table edit or
// approving a Kanban move.
//
// [Decimal] preserves base-ten precision. Numeric fields accept a dot or
// comma decimal separator as configured. Percentage values express percentage
// points, and currency codes are separate from amounts. [Date] represents a
// Gregorian calendar date without a time zone. A zero date represents an open
// bound in a [DateRange]. Keep password values out of logs.
//
// [AutoComplete] and [LookupField] accept an explicit GoYUI app for dispatch.
// Searches run on workers. A superseding query or unmount cancels the previous
// request, so search providers should honor the context. Choice IDs are stable
// across selection and lookup results.
//
// GoYUI's default catalog includes business descriptors. Call [Register]
// to add the group separately.
package business
