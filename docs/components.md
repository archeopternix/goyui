## Components

Components are composite widgets from the GoYUI root package (`github.com/archeopternix/goyui`) and the examples. Go has no class inheritance, so each entry states what the widget is built on.

### Code block

Description: A read-only, monospace display of preformatted source. It is horizontally scrollable and has a tinted, bordered background from the active theme. Tabs are expanded to spaces. It uses an embedded Go Mono font. The Markdown viewer uses it for fenced code. Built on a `yui.Box` containing a horizontal scroll view.

Public API:
- `CodeBlock(source string) yui.Component` Creates the block. Trailing newlines are removed.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/components/code-block/main.go](../examples/components/code-block/main.go)

### Directory picker

Description: A button that opens a native directory chooser and binds the selected path to a string value. It is a `PathPicker` in directory mode, and `Button()` creates a `yui.Button`. Native dialogs are available on Windows and macOS only; on other platforms an error dialog is shown. Cancelling keeps the existing value. Requires a `*yui.App`.

Public API:
- `DirectoryPicker(app *yui.App, label string, value yui.Value[string]) *PathPicker` Creates the picker.
- `(*PathPicker) Button() *yui.ButtonBuilder` Creates the button. Errors are shown in a dialog.
- `(*PathPicker) Choose() error` Opens the native dialog on the UI thread and binds the result. Returns an error if the dialog fails or the platform is unsupported.
- `(*PathPicker) Select(path string) error` Validates and binds a path. The path must be an existing directory.

Callbacks: None.

Example: [examples/components/directory-picker/main.go](../examples/components/directory-picker/main.go)

### File picker

Description: A button that opens a native file chooser, filtered by the given extensions, and binds the selected file path. It is a `PathPicker` in file mode. Extensions are normalized, so `".md"`, `"md"`, and `"*.md"` are equivalent. A file that does not match the extensions, or is not a regular file, is rejected with an error.

Public API:
- `FilePicker(app *yui.App, label string, value yui.Value[string], extensions ...string) *PathPicker` Creates the picker.
- `(*PathPicker) Button() *yui.ButtonBuilder` Creates the button. Same as Directory picker.
- `(*PathPicker) Choose() error` Opens the native file dialog. Same as Directory picker.
- `(*PathPicker) Select(path string) error` Validates and binds a file path. Same as Directory picker.

Callbacks: None.

Example: [examples/components/file-picker/main.go](../examples/components/file-picker/main.go)

### File drop

Description: Accepts a single file dropped anywhere on the window, checks it against the picker's extensions, and binds it to the picker's value. It is a method on `PathPicker`, so it works with File picker and not as a standalone component. Dropping more than one path shows an error. Register it before the window runs, and call the returned function after the run ends to remove the drop target.

Public API:
- `(*PathPicker) AcceptWindowDrops(enabled func() bool) func()` Registers the window-wide drop target. `enabled` is checked on the UI thread before a drop is applied. The returned function unregisters the target.

Callbacks:
- `enabled func() bool`

Example: [examples/components/file-drop/main.go](../examples/components/file-drop/main.go)

### Job actions

Description: Simulate, Start, and Cancel buttons that drive a `Job`. `JobActionsWithRetry` also adds a Retry button for failed execute runs. Button states follow the job's ready and active signals. Start and Simulate call the host's `start(mode)` callback, which snapshots the inputs and calls `Job.Start`. Errors are shown in a dialog. Built on `yui.Row` of buttons.

Public API:
- `JobActions(job *Job, start func(JobMode) error) yui.Component` Creates the action row.
- `JobActionsWithRetry(job *Job, start func(JobMode) error) yui.Component` Creates the action row with Retry.
- `NewJob(app *yui.App) *Job` Creates an idle job bound to the app's UI dispatcher. (Companion type.)
- `(*Job) Start(ctx context.Context, mode JobMode, work func(context.Context, *JobRun) error) error` Starts one cancellable worker. Returns an error if a job is already running.
- `(*Job) Cancel()` Requests cooperative cancellation on the UI thread.
- `(*Job) Ready() state.ReadonlySignal[bool]` Reports whether a new run can start.
- `(*Job) Active() state.ReadonlySignal[bool]` Reports whether cancellation can still be requested.
- `(*Job) Result() state.ReadonlySignal[JobResult]` Exposes the current mode, state, and terminal error.
- `(*Job) Progress() state.ReadonlySignal[float64]` Exposes normalized progress from 0 to 1.
- `(*Job) CanClose() bool` Returns false while a run or its cleanup is still active.
- `(*Job) CloseGuard() bool` Returns true when closing is allowed. Otherwise it requests cancellation and vetoes the close.
- `(*Job) Reset() error` Restores an idle job. Fails while a run is active.
- `(*Job) Wait()` Waits for workers after the app's run returns.
- `(*JobRun) ReportProgress(ctx context.Context, fraction float64) error` Reports progress from 0 to 1 from a worker. Updates are coalesced onto the UI thread.
- `(*JobRun) Mode() JobMode` Returns `Execute` or `Simulate`, so the worker can decide what to do.
- `JobMode` (type) `Execute`, `Simulate`.
- `JobState` (type) `JobIdle`, `JobRunning`, `JobCancelling`, `JobSucceeded`, `JobFailed`, `JobCancelled`.
- `JobResult` (struct) `Mode JobMode`, `State JobState`, `Err error`.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `start func(JobMode) error`
- `work func(context.Context, *JobRun) error`

Example: [examples/components/job-actions/main.go](../examples/components/job-actions/main.go)

### Job progress

Description: Status text and a progress bar for a `Job`. The status shows the current state, such as "Running". On failure it includes the error text, and a successful simulation shows "Simulation complete". Built on `yui.Column` with a native label bound to `Job.Result` and a `ProgressBar` bound to `Job.Progress`.

Public API:
- `JobProgress(job *Job) yui.Component` Creates the status and progress display.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/components/job-progress/main.go](../examples/components/job-progress/main.go)

### Log viewer

Description: A viewer for a log file. By default it shows the five latest lines. Users can open the full log, page through it in 2 KiB pages, follow the live tail, copy the displayed page, or copy the whole log if it is 4 MiB or smaller. The file is polled every 150 ms on a worker. The caller owns the file and must open it for reading and writing, with writes appended at the end, and keep it open while the viewer is mounted. Place it in a scroll layout when the viewport is small. Built on `yui.Column`, monospace text rows, and navigation buttons.

Public API:
- `LogViewer(app *yui.App, file *os.File) yui.Component` Creates the viewer.
- `LogViewerWithState(app *yui.App, file *os.File, state *LogViewState) yui.Component` Creates the viewer and keeps its navigation when the component is rebuilt. Use one mounted viewer per state.
- `LogViewState` (struct) Holds the requested page. The zero value starts with the five-line preview.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/components/log-viewer/main.go](../examples/components/log-viewer/main.go)

### Markdown viewer

Description: Renders a subset of Markdown as native widgets. It supports headings (levels 1 to 6, with two sizes), paragraphs, nested bullet lists using `-`, `+`, or `*`, and fenced code blocks, which are shown with Code block. Links are displayed as plain text. Other Markdown syntax is not handled. Built on `yui.Column` with text paragraphs and code blocks.

Public API:
- `MarkdownViewer(markdown string) yui.Component` Creates the viewer.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/components/markdown-viewer/main.go](../examples/components/markdown-viewer/main.go)

### Notification

Description: A bordered message panel with a bold title, message text, and optional Acknowledge and Dismiss buttons. Each button appears only when its callback is non-nil. `Notification` uses a neutral panel. `NotificationWithSeverity` adds a themed accent. Built on `yui.Panel` and `yui.Row`.

Public API:
- `Notification(title, message string, acknowledge, dismiss func()) yui.Component` Creates a neutral notification.
- `NotificationWithSeverity(severity NotificationSeverity, title, message string, acknowledge, dismiss func()) yui.Component` Creates a notification with a severity accent. Values outside the defined constants are shown as neutral.
- `NotificationSeverity` (type) `NotificationInfo` (blue), `NotificationWarning` (yellow), `NotificationError` (red).
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `acknowledge func()`
- `dismiss func()`

Example: [examples/components/notification/main.go](../examples/components/notification/main.go)

### Search box

Description: A text field for search queries. After the user stops typing for `delay`, `search` runs on the UI thread. A newer edit cancels the pending call. Pressing Enter runs the search immediately. Built on a text field, and the search is dispatched through the app's worker queue.

Public API:
- `(*App) SearchBox(ctx context.Context, label string, value yui.Value[string], delay time.Duration, search func(string)) *yui.TextFieldBuilder` Creates the search field. It returns a text-field builder, so the usual text-field methods can be chained.

Callbacks:
- `search func(string)`

Example: [examples/components/search-box/main.go](../examples/components/search-box/main.go)

### Settings panel

Description: A panel that wraps settings content with Apply and Reset buttons. It stores no settings itself; the buttons call the given callbacks. Built on `yui.Panel`.

Public API:
- `SettingsPanel(content yui.Component, apply, reset func()) yui.Component` Creates the panel.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `apply func()`
- `reset func()`

Example: [examples/components/settings-panel/main.go](../examples/components/settings-panel/main.go)

### Status bar

Description: A single line of status text below a divider. It updates when the bound signal changes. It is usually placed at the bottom of a window layout. Built from `Separator` and a bound label.

Public API:
- `StatusBar(message state.ReadonlySignal[string]) yui.Component` Creates the status bar. `state` is `github.com/gogpu/ui/state`.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/components/status-bar/main.go](../examples/components/status-bar/main.go)

### Toast

Description: A panel with a short message and a Dismiss button. The widget has no timer, so the host is responsible for removing it. Built on `yui.Panel` and `yui.Row`.

Public API:
- `Toast(message string, dismiss func()) yui.Component` Creates the toast.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `dismiss func()`

Example: [examples/components/toast/main.go](../examples/components/toast/main.go)

### Wizard

Description: A multi-step flow that shows one step at a time, with the heading "Step n of m · title". It provides Back, Next or Finish, and Cancel buttons. Next runs the step's `Validate` function, and if it returns an error the error is shown and navigation is blocked. Finish on the last step calls `finish`. Cancel returns to the first step and calls `cancel`. The current step is kept in `step`. Content is swapped inside a `yui.Region`.

Public API:
- `Wizard(step yui.Value[int], steps []WizardStep, onStep func(int), finish, cancel func()) yui.Component` Creates the wizard. An empty `steps` slice shows a placeholder message.
- `WizardStep` (struct) `Title string`, `Content yui.Component`, `Validate func() error`.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onStep func(int)`
- `finish func()`
- `cancel func()`
- `WizardStep.Validate func() error`

Example: [examples/components/wizard/main.go](../examples/components/wizard/main.go)
