## Navigation

Navigation widgets from the GoYUI root package (`github.com/archeopternix/goyui`). Most are wrappers around GoGPU/UI controls. Go has no class inheritance, so each entry states what the widget is built on.

Shared types:
- `RadioOption` (struct) `ID, Label string` Used by Stripe.
- `TreeNode` (struct) `ID, Label string`, `Expanded bool`, `Children []TreeNode` Used by Tree.

### Collapsible

Description: A section with a title and a disclosure state bound to a value. The content is shown only while expanded. It is built on the GoGPU/UI `core/collapsible` widget.

Public API:
- `Collapsible(title string, expanded yui.Value[bool], content Component, onToggle func(bool)) Component` Creates the section.

Callbacks:
- `onToggle func(bool)`

Example: [examples/navigation/collapsible/main.go](../examples/navigation/collapsible/main.go)

### Dialog

Description: Modal native dialogs, shown on the UI thread through the app. `Alert` shows a message with a Close button. `Confirm` asks a yes or no question and reports the answer once, including when the dialog is dismissed. `ShowDialog` shows custom content with actions. Dialogs are built on the GoGPU/UI `core/dialog` widget and are methods on `App`.

Public API:
- `(*App) Alert(title, message string)` Shows an informational dialog with a Close button.
- `(*App) AlertWithOptions(title, message string, dismissal DialogOptions)` Shows an informational dialog with configurable dismissal.
- `(*App) Confirm(title, message string, result func(bool)) error` Shows a Cancel and Confirm dialog. `result` is called once.
- `(*App) ConfirmWithOptions(title, message string, options DialogOptions, result func(bool)) error` Same as Confirm with configurable dismissal.
- `(*App) ShowDialog(title string, content Component, onClose func(), actions ...DialogAction) error` Shows a dialog with custom content and actions.
- `(*App) ShowDialogWithOptions(title string, content Component, options DialogOptions, onClose func(), actions ...DialogAction) error` Same as ShowDialog with configurable dismissal.
- `DialogAction` (struct) `Label string`, `Default bool`, `Action func()` A dialog button.
- `DialogOptions` (struct) `KeepOpenOnBackdrop bool`, `DisableEscape bool` Controls how the dialog can be dismissed. By default, a click on the backdrop or Escape closes it.

Callbacks:
- `result func(bool)`
- `onClose func()`
- `DialogAction.Action func()`

Example: [examples/navigation/dialog/main.go](../examples/navigation/dialog/main.go)

### Dock

Description: A layout with a central content area and a tool panel docked to the left or right side. It is built on the GoGPU/UI `core/docking` host. The panel has a title and can be used for inspectors, tool windows, or file trees.

Public API:
- `Dock(center, panel Component, title string, right bool) Component` Creates the dock. `right` selects the right side, and the default is the left.

Callbacks: None.

Example: [examples/navigation/dock/main.go](../examples/navigation/dock/main.go)

### Menu

Description: A menu bar with top-level menus, nested submenus, and commands. It is built on the GoGPU/UI `core/menu` widget. A menu item with children opens a submenu, and an item without children runs its action.

Public API:
- `MenuBar(menus ...MenuItem) Component` Creates the menu bar.
- `MenuItem` (struct) `Label string`, `Action func()`, `Children []MenuItem` A menu command, or a submenu when `Children` is set.

Callbacks:
- `MenuItem.Action func()`

Example: [examples/navigation/menu/main.go](../examples/navigation/menu/main.go)

### Popover

Description: A small outlined button that toggles a floating content panel anchored below it. The panel is 270 x 100 px and closes when dismissed. `onShow` and `onHide` report its state. It is built on the GoGPU/UI `core/popover` widget and a small outlined button.

Public API:
- `Popover(label string, content Component, onShow, onHide func()) Component` Creates the popover trigger and panel.

Callbacks:
- `onShow func()`
- `onHide func()`

Example: [examples/navigation/popover/main.go](../examples/navigation/popover/main.go)

### Split

Description: Two panels separated by a draggable divider. The split ratio is bound to a value and each panel has a minimum width. It is built on the GoGPU/UI `core/splitview` widget. Only the divider takes drag gestures, so nested panels keep their own input.

Public API:
- `Split(left, right Component, minLeft, minRight int, ratio yui.Value[float32]) Component` Creates the split view. `ratio` is the fraction of the width given to the left panel.

Callbacks: None.

Example: [examples/navigation/split/main.go](../examples/navigation/split/main.go)

### Stripe

Description: A narrow side navigation strip with labelled buttons, 85 px wide. Each button has a stable ID, and the active button is bound to a value. It is built on the GoGPU/UI `core/stripe` widget. Use it for primary navigation between sections.

Public API:
- `Stripe(options []RadioOption, selected yui.Value[string], onSelect func(string)) Component` Creates the strip. `selected` holds the active option ID.

Callbacks:
- `onSelect func(string)`

Example: [examples/navigation/stripe/main.go](../examples/navigation/stripe/main.go)

### Tabs

Description: A set of tabs, each with a label and content. Only the selected tab's content is shown. A disabled tab cannot be selected and may omit its content. It is built on the GoGPU/UI `core/tabview` widget.

Public API:
- `Tabs(tabs []Tab, selected yui.Value[int], onSelect func(int)) Component` Creates the tab view. `selected` is the zero-based index.
- `Tab` (struct) `Label string`, `Content Component`, `Disabled bool`.

Callbacks:
- `onSelect func(int)`

Example: [examples/navigation/tabs/main.go](../examples/navigation/tabs/main.go)

### Toolbar

Description: A compact row of text buttons for commands, with a fixed height. It is built on the GoGPU/UI `core/button` widget in small text-only style, arranged in a horizontal box.

Public API:
- `Toolbar(height int, actions ...ToolAction) Component` Creates the toolbar.
- `ToolAction` (struct) `Label string`, `Action func()` A toolbar command.

Callbacks:
- `ToolAction.Action func()`

Example: [examples/navigation/toolbar/main.go](../examples/navigation/toolbar/main.go)

### Tree

Description: A hierarchy of nodes with expand and collapse, built on the GoGPU/UI `core/treeview` widget. Rows are 32 px high, and selection is reported by node ID. The tree is rebuilt when the root signal changes. `TreeWithSelection` adds multi-node selection through `ViewSelection`.

Public API:
- `Tree(label string, root state.ReadonlySignal[TreeNode], selected yui.Value[string], onSelect func(string)) Component` Creates the tree.
- `TreeWithSelection(label string, root yui.ReadonlyValue[TreeNode], cursor yui.Value[string], selection yui.ViewSelection[string]) Component` Creates the tree with multi-node selection.

Callbacks:
- `onSelect func(string)`

Example: [examples/navigation/tree/main.go](../examples/navigation/tree/main.go)
