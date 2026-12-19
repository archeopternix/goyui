## Display

Display widgets from the GoYUI root package (`github.com/archeopternix/goyui`). Go has no class inheritance, so each entry states what the widget is built on.

### Text

Description: A static or dynamic text label that returns a `*TextBuilder`. It is built on the GoGPU/UI `primitives.TextWidget` and uses the theme's body size and sans-serif font unless overridden. `TextFunc` recomputes its text, and re-lays it out when observed signals change. `Label(text)` is an alias for `Text`.

Public API:
- `Text(text string) *TextBuilder` Creates a static text label.
- `TextFunc(text func() string, bindings ...TextBinding) *TextBuilder` Creates a label whose text is computed by a function. `bindings` lists the signals that trigger a refresh.
- `Observe[T any](value state.ReadonlySignal[T]) TextBinding` Declares a signal dependency for `TextFunc`.
- `(*TextBuilder) Size(size int) *TextBuilder` Sets the font size in logical pixels.
- `(*TextBuilder) Bold() *TextBuilder` Applies bold styling.
- `(*TextBuilder) Monospace() *TextBuilder` Selects the fixed-width font.
- `(*TextBuilder) Build() (Node, error)` Snapshots the text presentation.

Callbacks:
- `text func() string`

Example: [examples/display/text/main.go](../examples/display/text/main.go)

### Badge

Description: A count indicator built on the GoGPU/UI `core/badge` widget. The count is capped visually at 99. Zero is hidden unless `showZero` is true. Use it for counts such as unread items.

Public API:
- `Badge(count state.ReadonlySignal[int], showZero bool) yui.Component` Creates the badge, which updates when `count` changes.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/display/badge/main.go](../examples/display/badge/main.go)

### Chip

Description: A selectable chip built on the GoGPU/UI `core/chip` widget. Its selected state is two-way bound to a value, and `onChange` is called when it changes. Use it for filters or tags that can be toggled.

Public API:
- `Chip(label string, selected yui.Value[bool], onChange func(bool)) yui.Component` Creates the chip.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(bool)`

Example: [examples/display/chip/main.go](../examples/display/chip/main.go)

### Data table

Description: A virtualized table built on the GoGPU/UI `core/datatable` widget. Cell text is supplied by a callback that receives the row index and column ID. Columns marked `Sortable` call `onSort(columnID, ascending)`. `DataTableWithSelection` highlights a set of rows through `ViewSelection`. Ctrl-click toggles a row, and Shift-click extends the selection.

Public API:
- `DataTable(label string, columns []TableColumn, count state.ReadonlySignal[int], selected yui.Value[int], cell func(int, string) string, onSelect func(int), onSort func(string, bool)) yui.Component` Creates the table. `cell(row, columnID)` returns the text.
- `DataTableWithSelection(label string, columns []TableColumn, count yui.ReadonlyValue[int], cursor yui.Value[int], cell func(int, string) string, selection yui.ViewSelection[int], onSort func(string, bool)) yui.Component` Creates the table with multi-row selection. `cursor` tracks the focused row.
- `TableColumn` (struct) `ID, Title string`, `Width int`, `Sortable bool`.
- `ViewSelection[T]` (struct) `Contains func(T) bool` reports whether an item is selected. `Choose func(T, SelectionAction)` handles a selection gesture. `SelectionAction` is `SelectOnly`, `SelectToggle`, or `SelectRange`.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `cell func(int, string) string`
- `onSelect func(int)`
- `onSort func(string, bool)`
- `ViewSelection[T].Contains func(T) bool`
- `ViewSelection[T].Choose func(T, SelectionAction)`

Example: [examples/display/data-table/main.go](../examples/display/data-table/main.go)

### Grid view

Description: A virtualized grid of text cells built on the GoGPU/UI `core/gridview` widget. Each row string is one cell, with automatic columns and 150 x 54 px cells. `GridViewWithSelection` adds multi-cell selection through `ViewSelection`.

Public API:
- `GridView(label string, rows state.ReadonlySignal[[]string], selected yui.Value[int], onSelect func(int)) yui.Component` Creates the grid.
- `GridViewWithSelection(label string, rows yui.ReadonlyValue[[]string], cursor yui.Value[int], selection yui.ViewSelection[int]) yui.Component` Creates the grid with multi-cell selection.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSelect func(int)`

Example: [examples/display/grid-view/main.go](../examples/display/grid-view/main.go)

### GPU view

Description: A GPU-rendered view built on the GoGPU/UI `core/gpuview` widget. The current implementation draws an animated triangle into an offscreen GPU texture. `position`, from 0 to 1, moves the drawing viewport horizontally. `onError` is called once if the GPU device or texture is unavailable. It is a method on `App`, which supplies the GPU device.

Public API:
- `(*App) TriangleView(width, height int, position state.ReadonlySignal[float64], onError func(error)) yui.Component` Creates the view at the given logical size.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onError func(error)`

Example: [examples/display/gpu-view/main.go](../examples/display/gpu-view/main.go)

### Image

Description: A raster image, scaled to fit with cover cropping and rounded corners. It is built on `primitives.ImageWidget` with a custom raster view. The width is limited by `maxWidth` and the available space, the height by `maxHeight`, and `alt` provides accessible text.

Public API:
- `Image(src image.Image, alt string, maxWidth, maxHeight, radius int) yui.Component` Creates the image view. `image` is Go's standard `image` package. Use `media.DecodeImage` to load untrusted input safely.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/display/image/main.go](../examples/display/image/main.go)

### Line chart

Description: A line chart built on the GoGPU/UI `core/linechart` widget. The Y axis is fixed at 0 to 100. When `limit` is greater than zero, only the latest `limit` values are shown. It is useful for live metrics such as CPU or throughput percentages.

Public API:
- `LineChart(label string, points state.ReadonlySignal[[]float64], limit int) yui.Component` Creates the chart.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/display/line-chart/main.go](../examples/display/line-chart/main.go)

### List

Description: A virtualized list of text rows with single selection, built on the GoGPU/UI `core/listview` widget. Rows have a fixed height and use the Consolas 12 px font. `ListWithSelection` adds multi-row selection through `ViewSelection`.

Public API:
- `List(rows state.ReadonlySignal[[]string], selected yui.Value[int], rowHeight int, onSelect func(int)) yui.Component` Creates the list.
- `ListWithSelection(rows yui.ReadonlyValue[[]string], cursor yui.Value[int], rowHeight int, selection yui.ViewSelection[int]) yui.Component` Creates the list with multi-row selection.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSelect func(int)`

Example: [examples/display/list/main.go](../examples/display/list/main.go)

### Progress bar

Description: A horizontal bar built on the GoGPU/UI `core/progressbar` widget. It displays a read-only value in the range 0 to 1. By default it shows a percentage label.

Public API:
- `ProgressBar(value state.ReadonlySignal[float64]) yui.Component` Creates the bar with its percentage label.
- `ProgressBarWithLabel(value state.ReadonlySignal[float64], showLabel bool) yui.Component` Creates the bar and controls whether the percentage label is shown.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/display/progress-bar/main.go](../examples/display/progress-bar/main.go)

### Progress indicator

Description: A circular indicator built on the GoGPU/UI `core/progress` widget. It shows a determinate value from 0 to 1, or an indeterminate spinner. With reduced motion enabled in the appearance settings, the spinner is drawn static.

Public API:
- `Indicator(size int, value state.ReadonlySignal[float64], indeterminate bool) yui.Component` Creates the indicator. `size` is in logical pixels, and `value` is ignored while the indicator is indeterminate.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/display/progress-indicator/main.go](../examples/display/progress-indicator/main.go)
