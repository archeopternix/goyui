## Layout

Layout widgets from the GoYUI root package (`github.com/archeopternix/goyui`). They arrange other components and build on GoGPU/UI layout algorithms (`layout.GridLayout`, `layout.FlexLayout`, `layout.StackLayout`) and primitives such as `primitives.BoxWidget`. Go has no class inheritance, so each entry states what the widget is built on.

Shared types used by several layout widgets:
- `Alignment` (type) `Start`, `Center`, `End`, `Stretch`. Sets cross-axis placement.
- `Surface` (type) `Transparent`, `Raised`, `AccentTint`. Sets a box background.

### Row

Description: A horizontal layout that places children left to right with a gap, padding, and optional alignment. It is built on a horizontal `primitives.BoxWidget` (HBox). `Row()` returns a `*RowBuilder`, which is an alias of `LayoutBuilder` and shares its methods with Column and Grid.

Public API:
- `Row() *RowBuilder` Creates a horizontal layout.
- `(*LayoutBuilder) ID(id string) *LayoutBuilder` Sets a unique ID within the window.
- `(*LayoutBuilder) Children(children ...Component) *LayoutBuilder` Sets the children in order.
- `(*LayoutBuilder) Padding(pixels int) *LayoutBuilder` Sets the space around the children.
- `(*LayoutBuilder) Gap(pixels int) *LayoutBuilder` Sets the space between children.
- `(*LayoutBuilder) Align(alignment Alignment) *LayoutBuilder` Sets the cross-axis placement of children.
- `(*LayoutBuilder) Build() (Node, error)` Snapshots and validates the layout and its descendants.

Callbacks: None.

Example: [examples/layout/row/main.go](../examples/layout/row/main.go)

### Column

Description: A vertical layout that stacks children top to bottom. Children stretch across the cross axis by default. It is built on a vertical `primitives.BoxWidget` (VBox). `Column()` returns a `*ColumnBuilder`, with the same methods as Row.

Public API:
- `Column() *ColumnBuilder` Creates a vertical layout.
- `(*LayoutBuilder) ID`, `Children`, `Padding`, `Gap`, `Align`, `Build` Same as Row.

Callbacks: None.

Example: [examples/layout/column/main.go](../examples/layout/column/main.go)

### Box

Description: A themed container for a group of components, with optional fixed size, padding, gap, corner radius, direction, alignment, and surface. A surface of `Raised` or `AccentTint` paints a themed background, and `Border` adds an outline. It is built on `primitives.BoxWidget`, wrapped in a themed box when a surface or border is set.

Public API:
- `Box(style BoxStyle, children ...Component) yui.Component` Creates the container.
- `BoxStyle` (struct) `Width, Height int` (0 leaves the size unbounded), `PaddingX, PaddingY int`, `Gap, Radius int`, `Horizontal bool`, `Align Alignment`, `Surface Surface`, `Border bool`.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/layout/box/main.go](../examples/layout/box/main.go)

### Expanded

Description: Makes a child fill the space left over by its siblings inside a `Row` or `Column`. It is built on `primitives.Expanded`. Use it for the main content area of a toolbar or the flexible input in a row.

Public API:
- `Expanded(child Component) Component` Wraps the child so it takes the remaining space.

Callbacks: None.

Example: [examples/layout/expanded/main.go](../examples/layout/expanded/main.go)

### Flex

Description: A flexbox-style layout that places items in one or more rows, with per-item grow factors. Rows can wrap when there is not enough width. It is built on `layout.FlexLayout`, and each item's grow factor is applied as a flex style.

Public API:
- `Flex(gap int, wrap bool, align Alignment, items ...FlexItem) Component` Creates the flex layout.
- `FlexItem` (struct) `Content Component`, `Grow float32`. The relative share of free space the item takes.

Callbacks: None.

Example: [examples/layout/flex/main.go](../examples/layout/flex/main.go)

### Grid

Description: A row-major grid with a fixed number of equal-width columns and a gap between cells. It is built on `layout.GridLayout` with fractional tracks. `Grid(columns)` returns a `*GridBuilder`, which shares the methods of Row and Column.

Public API:
- `Grid(columns int) *GridBuilder` Creates a grid. `columns` must be positive.
- `(*LayoutBuilder) ID`, `Children`, `Padding`, `Gap`, `Build` Same as Row. Grid children fill cells from left to right and top to bottom.

Callbacks: None.

Example: [examples/layout/grid/main.go](../examples/layout/grid/main.go)

### Panel

Description: A bordered column with a themed background and corner radius, used to group related content. The padding comes from the active theme unless `Padding` is set. It is built on a column layout wrapped in a themed box. `Panel()` returns a `*ColumnBuilder`.

Public API:
- `Panel() *ColumnBuilder` Creates a bordered panel.
- `(*LayoutBuilder) ID`, `Children`, `Padding`, `Gap`, `Align`, `Build` Same as Column.

Callbacks: None.

Example: [examples/layout/panel/main.go](../examples/layout/panel/main.go)

### Repaint boundary

Description: Caches the drawing of a component subtree, so the subtree is redrawn only when it is invalidated. Use it for expensive, rarely changing content such as a complex tile. It is built on `primitives.NewRepaintBoundary`. It does not change the layout.

Public API:
- `RepaintBoundary(content Component) Component` Wraps the content in a cached drawing boundary.

Callbacks: None.

Example: [examples/layout/repaint-boundary/main.go](../examples/layout/repaint-boundary/main.go)

### Scroll view

Description: A scrollable container. `Scroll()` creates a vertically scrollable column built on the GoGPU/UI `core/scrollview` widget. `ScrollContent` makes any component scrollable and can scroll in both directions. Use it when content can exceed the available area.

Public API:
- `Scroll() *ColumnBuilder` Creates a vertically scrollable column. The builder methods match Column.
- `ScrollContent(child Component, horizontal bool, onScroll func(x, y float32)) Component` Makes the child scrollable. `horizontal` enables scrolling in both directions, and `onScroll` receives the scroll offsets.

Callbacks:
- `onScroll func(x, y float32)`

Example: [examples/layout/scroll-view/main.go](../examples/layout/scroll-view/main.go)

### Separator

Description: A one-pixel horizontal divider that uses the theme's divider color. It is built on a fixed-height themed box.

Public API:
- `Separator() Component` Creates the divider.

Callbacks: None.

Example: [examples/layout/separator/main.go](../examples/layout/separator/main.go)

### Stack

Description: Overlays its children in drawing order, aligned to the start, center, or end. It is built on `layout.StackLayout` with a Z-direction stack. Use it to place a badge over an image or a label over a panel.

Public API:
- `Stack(align Alignment, children ...Component) Component` Creates the stack. The first child is drawn first, at the back.

Callbacks: None.

Example: [examples/layout/stack/main.go](../examples/layout/stack/main.go)
