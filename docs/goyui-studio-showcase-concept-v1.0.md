# GoYUI Studio — Widget Showcase and Playground

Version 1.0 | Implementation concept for Codex | Based on GoYUI implementation concept v1.5, sections 7–10 and 37–41.

## 1. Objective

Build a single native desktop reference application demonstrating all 37 standard catalog elements and, when available, all 15 general application components. It must demonstrate actual interactions, not static screenshots. The showcase is a consumer of GoYUI, not a second GUI framework. Use public Fluent Go APIs; optional declarative tooling is a separate build variant. Do not introduce business, media or dashboard package dependencies merely to inflate coverage.

## 2. Application shell

Default window 1440 × 900 logical pixels, minimum target 900 × 650 subject to backend support. Menu: File (Reset, Exit), View (theme, light/dark, event monitor), Widgets (search, catalog), Help (About, documentation). Toolbar: reset demo, search, theme selector, event monitor toggle. Three resizable panes: left navigation tree; center tabs Preview, Go, YAML, JSON, Documentation; right inspector. Bottom collapsible event monitor and status bar. Use standard window decorations by default; demonstrate TitleBar separately. On narrow windows collapse inspector into a tab or pane. Keyboard navigation, focus, accessible labels and clear feedback required.

## 3. Demonstration pages and acceptance actions

| Page | Standard widgets | Interaction and acceptance |
|---|---|---|
| Overview | Box, Text, Image, Grid, Badge, Chip | Show embedded original sample artwork; filter catalog by category using chips; show actual implemented/registered counts, never hardcoded success counts. |
| Input controls | Button, Checkbox, Radio, TextField, Dropdown, Slider | Click button variants; disabled button cannot activate; edit text, submit, clear, validate; change check/radio/dropdown selections; slider changes live bound label; reset restores initial values. Demonstrate indeterminate checkbox only if supported. |
| Layout playground | HBox, VBox, Grid, Flexbox, Stack, Expanded, Box, ScrollView | Adjust padding, gap, alignment, wrap, tracks and grow; resize window; scroll overflow; overlay a badge without blocking unrelated controls. Remount only demo subtree when structural configuration changes. |
| Data explorer | ListView, GridView, TreeView, DataTable, ScrollView | Use deterministic synthetic products/folders; search, select, activate, expand/collapse, sort; share stable selection IDs across views; demonstrate empty state and virtualized 10,000 rows without eager widget creation. |
| Navigation | TabView, SplitView, Collapsible, Docking, Toolbar, Menu, Stripe, TitleBar | Switch tabs, resize panes, collapse section, activate commands from toolbar/menu and shortcuts; dock/undock if supported; demonstrate custom titlebar in isolated secondary window, not in primary shell. |
| Dialogs and feedback | Dialog, Popover, Badge, Chip | Open alert/confirm/custom dialog; confirm and cancel produce distinct event records; anchored popover dismisses by outside click/Escape if supported; update badge; select/remove chip where supported. |
| Charts and progress | LineChart, ProgressBar, Progress | Show bounded synthetic signal history, start/pause/reset data feed, adjust rate, bind normalized progress; demonstrate spinner and circular progress; point selection only if backend supports it. |
| File explorer | Image, ListView, TreeView, DataTable | Use FilePicker, DirectoryPicker, FileDropZone and SearchBox; select/cancel/drop paths and validate filters; default sandbox fixture directory, external paths only by user selection; no implicit recursive scan or writes. |
| Background jobs | Button, ProgressBar, Progress, ScrollView | Run a deterministic mock conversion; simulate, start, cancel and retry; expose progress and log tail; open paged viewer and copy text; verify close guard while active; no destructive file processing. |
| Forms and settings | Grid, TextField, Dropdown, Checkbox, Radio, Button | Sample project settings form: name, format, quality, output path, notifications; TextArea notes, validation, apply/reset, three-step Wizard with back/next/finish/cancel. |
| Graphics and rendering | GPUView, RepaintBoundary, Image, Stack | Render a small animated triangle or gradient through verified GPU hook; resize and pause; compare cached versus uncached subtree and show invalidation; release resources on page exit; report unsupported backend explicitly. |
| Widget registry | DataTable, TreeView, TextField, TabView | Discover actual registered specs; search and filter; show standardized docs, properties, events, bindings, examples and supported platform constraints; export schema/catalog only if tooling is included. |

## 4. General components coverage (15)

| Component | Demo / required behavior |
|---|---|
| FilePicker | File explorer: choose, cancel, filter, drop. |
| DirectoryPicker | File explorer: choose and cancel destination. |
| FileDropZone | File explorer: accepted and rejected files. |
| LogPreview | Jobs: five latest lines and open viewer. |
| LogViewer | Jobs: bounded paging, live tail, copy, close. |
| JobActions | Jobs: start, simulate, cancel; prevent concurrent duplicate execution. |
| JobProgress | Jobs: determinate/indeterminate and terminal status. |
| StatusBar | Shell: current page, job status and counters. |
| Notification | Feedback: information, warning, error, action and dismiss. |
| Toast | Feedback: bounded queue, timed and manual dismissal. |
| SearchBox | Catalog/file explorer: debounced search, cancel stale result. |
| SettingsPanel | Forms: apply/reset; host-owned persistence only on request. |
| Wizard | Forms: validation gates, back, next, finish and cancel. |
| TextArea | Forms: multiline notes, reset and change events. |
| MarkdownViewer | Documentation: render safe subset; external links subject to host approval. |

## 5. Playground and documentation

Use WidgetSpec as the source for property descriptions, types, defaults, constraints, event signatures and examples. Render editor controls using standard widgets (bool -> checkbox; enum -> dropdown; bounded number -> slider or validated text input; string -> text field). Keep typed per-demo setters for supported editable properties; do not introduce reflection or arbitrary property mutation. Mark build-only, unsupported and read-only properties explicitly. Live state updates use Value[T]; structural changes build and validate a replacement subtree before unmounting the existing one. Invalid input preserves last valid preview. Reset restores demo defaults. Inspector updates do not produce feedback loops.

Go examples are curated compilable source fixtures for the pinned API; generator output only if implemented and checked. YAML/JSON snippets are validated against the application registry when declarative tooling is available. Label native-only callbacks as not serializable; show named-action equivalents only when registered. Copy buttons copy the displayed source. Documentation generated from real metadata, not manually duplicated. MarkdownViewer fallback: plain text. No remote links opened without user action.

## 6. Shared application state and event monitoring

Maintain per-application state: active page, theme, dark mode, selected widget/demo, filter text, monitor visibility, typed demo values. Page-local state and cancellation scopes are owned by the demo instance. Persist preferences only through an explicit host-owned settings path; reset demo never resets unrelated application preferences. All widgets on a shared demo use stable IDs.

Event record fields: timestamp, sequence, page, widget ID, event name, summarized payload, severity. Use a bounded ring (default 1,000 records) and throttle high-frequency slider/scroll/render events to a maximum display refresh of 10 Hz; keep terminal job events. No password/file content logging; redact full paths by default. Provide pause display, clear, copy selected records, filters by widget/severity. File logging only when explicitly selected; use a temp fixture for job log viewer. No direct UI calls from workers; use framework dispatcher and thread-safe bindings.

## 7. Background job scenario

Mock job: 50 deterministic items, cancellable 60 ms per item; configurable length for manual verification. Simulation validates options, reports planned item count, writes no conversion output. Execute processes fake items and logs progress; optional deterministic injected error at item 20; cancel stops cooperatively. UI remains responsive. State transitions: idle -> running -> succeeded/failed/cancelled; reset/retry returns to idle. Disable conflicting controls while running. Close guard requests cancellation/confirmation according to existing framework contract. Use temp directory for log fixture and remove owned temporary files on app exit. No network or external tools at runtime.

## 8. Proposed repository structure

```text
examples/showcase/
  main.go
  studio.go
  state.go
  catalog.go
  inspector.go
  events.go
  demo_input.go
  demo_layout.go
  demo_data.go
  demo_navigation.go
  demo_feedback.go
  demo_charts.go
  demo_files.go
  demo_jobs.go
  demo_forms.go
  demo_graphics.go
  demo_registry.go
  assets/          # embedded fixtures and generated/curated snippets
  README.md
```

Keep one package main until a genuinely reusable boundary emerges. Use a small concrete Demo descriptor (ID, Title, WidgetIDs, Build callback, optional Dispose callback), explicit registration slice, no init side effects. Core-only build must not import YAML parser or JSON Schema validator. Optional declarative variant can be selected using a documented build tag or separate entrypoint. Prefer embedded resources via go:embed.

## 9. Illustrative Fluent Go API

```go
func inputDemo() yui.Component {
    name := yui.NewValue("GoYUI Studio")
    return yui.Column().Gap(12).Children(
        yui.TextField("Name").Bind(name),
        yui.Button("Reset").OnClick(func() { name.Set("GoYUI Studio") }),
    )
}
```

The API follows the proposed v1.5 signatures, not a verified implementation. The actual shell uses the pinned public builders for tree, split, tabs and status; adapt names to the implemented API, never add duplicate wrappers solely for this demo. Avoid direct GoGPU calls except through the documented custom rendering extension hook.

## 10. Coverage and delivery

Track every catalog ID from section 37 of v1.5 with status: implemented + demonstrated, implemented + partial, unavailable, or not yet implemented. Alias names (Row/HBox, Column/VBox, Label/Text) represent one catalog element each. Do not count individual variants as new widgets. Denominator: 37 core plus 15 general components = 52. Registry-derived counts and a curated coverage map must agree. Distinguish actual registered support from planned coverage. No roadmap-only widget is required.

Stage A: shell, input, layout and jobs (initial P1). Stage B: data, navigation, feedback, forms, charts and file explorer (P2). Stage C: graphics, docking, titlebar, MarkdownViewer and registry integration (P3/advanced). Stage D: optional YAML/JSON live preview and schema export, when tooling exists. All four design systems (Fluent, Material, Cupertino, DevTools) and light/dark modes where supported. Theme changes should preserve demo values and selection; if runtime switching is unavailable, documented remount or restart is acceptable. No placeholder should be labeled functional.

## 11. Verification and constraints

Follow framework Go version and pinned dependencies; pure Go, CGO_ENABLED=0, no reflection in application code, no external runtime executables, no WebView, no globals or DI framework. gofmt and go build ./examples/showcase (from framework module root); build supported OS targets with CGO_ENABLED=0, actual manual GUI verification separately per platform. No new automated tests unless requested. Manual acceptance: every demonstrated action produces correct state and event; reset works; keyboard focus and layout resizing work; background tasks cancel and clean up; repeated navigation releases resources; virtual lists stay bounded; invalid property input reports error; theme switch preserves state; missing platform support is honestly indicated. Record actual verification platform, framework revision, unverified cases and coverage report in README. Compile success alone is not GUI verification.

Planning assumption: approximately 5–9 person-days for shell and basic pages, plus 5–10 for full coverage and inspector/docs if GoYUI APIs already exist; excludes implementing missing framework widgets, backend fixes and declarative tooling. No implementation or benchmark performed for this concept.
