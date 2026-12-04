# GoYUI — Implementation Concept v1.5

**Status:** Proposed architecture / implementation specification for Codex  
**Language:** English (implementation-oriented)  
**License:** MIT  
**Target:** Pure-Go desktop applications, initially Windows amd64  
**Reference applications:** dvsplit, pcdgopng, dvcapture-go, md_docparser

## 1. Executive summary

GoYUI is a lightweight declarative desktop application framework inspired by Thinlet. The **native, typed Fluent Go API is the primary authoring interface**. It uses method chaining and ordinary Go functions for composition. GoGPU/UI supplies widgets, layout, rendering and input. Optional YAML and JSON adapters are deferred until the native runtime is stable; all frontends converge on the same validated runtime model. Application logic remains in Go. This revision supersedes v1.3, retains Fluent Go as the native API and specifies a metadata-driven schema, strict wire validation, developer CLI and optional YAML-to-Go generator. Serialization remains outside the initial MVP critical path; metadata contracts and the external widget extension boundary are introduced during the native release. Sections 25–29 define the normative extension and documentation contract. Sections 30–36 add a developer-only Widget Package Manager for URL-based installation, version locking, generated registration, documentation and reproducible application builds. Sections 37–41 add the widget inventory, implementation actions, event contracts, ownership and delivery gates. This revision supersedes v1.4.

The principal goal is to reduce application-specific GUI code by moving reusable presentation, bindings, background jobs, file selection, logging and window lifecycle behavior into a shared library. GoYUI should remain useful for simple forms without requiring its higher-level job components.

For dvsplit, the target is approximately 185 application-specific Go lines and no YAML, with a stretch target below 200 lines for the existing GUI behavior, subject to feature parity and prototype results. The video engine, CLI and output semantics remain unchanged.

## 2. Context and alternatives

| Project | Relevant idea | Limitation for this design |
|---|---|---|
| [Thinlet](https://swingme.sourceforge.io/thinlet/overview.html) | External XML UI descriptions, separation of logic and presentation | Java runtime, legacy architecture |
| [GoEXML-Fyne](https://github.com/five-zombie/goexmlfyne) | XML descriptions and code generation | Fyne backend; desktop CGO constraints |
| [GoGPU/UI](https://github.com/gogpu/ui) | Go widgets, layouts, state, themes, events | External declarative runtime is the proposed GoYUI layer |
| [Go-GUI](https://github.com/go-gui-org/go-gui) | Alternative Go desktop framework | Does not establish the proposed YAML runtime |
| [Gova](https://github.com/nv404/gova) | Reactive composition | Fyne-based approach |
| [Fyne](https://github.com/fyne-io/fyne) | Mature desktop toolkit | Desktop CGO constraints |
| [Gooey](https://github.com/suda/go-gooey) | Declarative Go API | GTK dependency |
| [tviewyaml](https://github.com/cassdeckard/tviewyaml) | YAML-described forms and widgets | Terminal rather than GPU desktop |

These are architectural leads from the preceding research, not a fresh compatibility audit. Verify repository availability, licenses, exact features and versions before adopting any dependency. Do not copy alternative projects' implementation code without checking licensing.

### Why Fluent Go first?

Use a typed builder per widget, not a universal property bag. Go offers autocomplete, refactoring, compile-time method and binding checks, direct callbacks, loops, ordinary functions and reusable components without a template language. Static layouts require recompilation; optional YAML/JSON address that separate use case later. JSON is preferred for structured AI output. XML is out of scope.

Do not duplicate GoGPU's existing fluent widget API merely to rename methods: verify its current capabilities and wrap only where a common declarative model, lifecycle, bindings or higher-level application components add value. The framework's differentiator is reusable desktop behavior, not method chaining alone.

## 3. Requirements and non-goals

- Pure Go: `CGO_ENABLED=0`; no C/C++ bindings, Python, JS, browser, WebView or required external executable in deployed applications. Developer-only package management may invoke the approved Go toolchain; see sections 30–36.
- Native single-binary deployment using `go:embed`; OS graphics drivers and standard system libraries are allowed.
- Windows first; Linux/macOS supported only after native build and runtime verification. Do not promise parity merely from cross-compilation.
- Target project Go toolchain: Go 1.27 when available and approved; otherwise use the installed supported stable toolchain and record the actual version. Never declare an unavailable toolchain as a working prerequisite.
- Idiomatic Go, concrete types by default, interfaces at real boundaries only, no reflection in GoYUI runtime code (serialization libraries may use reflection), no DI framework or global mutable singleton.
- No new renderer, text engine, layout engine or duplication of existing GoGPU widgets unless a documented capability gap requires a small adapter.
- Context-aware asynchronous jobs; bounded queues, logs and UI updates; no UI-thread blocking.
- Theme delegation, keyboard navigation, DPI scaling and accessibility through backend capabilities; verify gaps.
- Strict typed API; deterministic errors with component path, and source location for later wire adapters.
- No visual designer, arbitrary scripting, remote execution, web framework or general workflow engine in v1.

## 4. Architecture

```mermaid
flowchart TD
  G[Typed Fluent Go builders] --> M[Validated runtime tree]
  Y[Optional YAML adapter] --> D[Wire model and strict decoder]
  J[Optional JSON adapter] --> D
  D --> R[Explicit binding and action resolution]
  R --> M
  M --> U[Core mount and lifecycle]
  C[Optional application components] --> M
  U --> B[GoGPU adapter]
  B --> W[GoGPU UI and windowing]
  A[Application services] --> C
```

The native runtime model holds typed specs and direct references to values, jobs and callbacks. The wire model contains only serializable IDs and properties. Resolve wire IDs to the same runtime specs before mounting; never serialize function pointers or require native applications to register string IDs. Both paths share semantic validation and widget mounting. Do not promise arbitrary native-to-YAML round trips: Go closures and live state cannot be reconstructed from serialization.

The root package owns the core builders, values and lifecycle. Optional `components` imports the root, never the reverse. A narrow `Component` boundary allows higher-level composition. One backend only initially; isolate volatile GoGPU APIs without speculative backend frameworks. Mount widgets on the backend's required UI thread.

## 5. Dependencies and feasibility gate

| Dependency | Role |
|---|---|
| github.com/gogpu/gogpu | Windowing, input, rendering integration |
| github.com/gogpu/ui | Widgets, layout, themes, state |
| github.com/gogpu/gg | 2D rendering, only if directly needed |
| go.yaml.in/yaml/v3 | Optional adapter only; assess v4 before pinning |
| encoding/json | Optional adapter only; JSON decoding and export |
| github.com/santhosh-tekuri/jsonschema/v6 | Optional adapter schema validation; not an MVP dependency |
| context, sync, io, io/fs, os, log/slog, embed | Standard library |

Before implementation, inspect and pin compatible module versions. Build a minimal window, textbox, signal, file dialog, drop target, async update and close guard with CGO disabled. Check UI dispatcher ownership, OS main-thread requirements, cancellation, theme switching and file-dialog availability. Record actual APIs in `docs/backend-capabilities.md`. Previous discussions identified GoGPU/UI registry, reactive signals, layouts, themes, drag/drop and software/GPU rendering as promising; these are not verified implementation contracts. Do not invent backend methods. If a capability is missing, provide a small adapter or explicitly mark it unsupported. Never silently substitute an external executable.

## 6. Repository structure

```text
goyui/
  go.mod
  LICENSE
  README.md
  AGENTS.md
  .gitignore
  app.go
  window.go
  component.go
  layout.go
  controls.go
  value.go
  action.go
  errors.go
  components/
    job.go
    jobview.go
    picker.go
    logviewer.go
    settings.go
  internal/backend/
  examples/hello/
  examples/form/
  examples/filejob/
  docs/backend-capabilities.md
  docs/migration-dvsplit.md
  .vscode/launch.json
  internal/widgetspec/  # Shared explicit metadata, introduced in native MVP
  schema/
    spec.go
    generator.go
    goyui-v1.schema.json
  cmd/yui-gen/
  # Later, optional serialization and developer tooling:
  declarative/
    yaml.go
    json.go
    validator.go
    diagnostic.go
    resolve.go
  cmd/goyui/
```

Keep the package count small. Split files by responsibility, not one package per widget. No YAML dependency in the native MVP. Optional adapters import the native API and components as needed. Ignore executables and build output.

## 7. Native component model and builder contracts

The API uses a small interface only at the composition boundary. Builders are concrete mutable pointers during construction; mounted specs are snapshots. A builder is not a live widget and is not goroutine-safe. Live changes use observable values. `Build` validates and copies slices and structural configuration, preserving only intentionally shared values and callbacks. Reject cycles, nil children, invalid dimensions, repeated IDs and unsupported layouts before showing a window. Reusing a builder in two positions creates independent mounted widgets sharing only explicitly referenced state.

```go
// Proposed public boundary, not a verified GoGPU API.
type Component interface {
    Build() (Node, error)
}

type Node struct {
    ID       string
    Spec     NativeSpec
    Children []Node
}

// Closed set of typed specs for core widgets; extension via an explicit
// custom component mount hook at the backend boundary if needed.
type NativeSpec interface { widgetSpec() }

type ButtonSpec struct {
    Text string
    Variant Variant
    Disabled bool
    EnabledWhen *Value[bool]
    OnClick func()
}
func (ButtonSpec) widgetSpec() {}

type ButtonBuilder struct { spec ButtonSpec }
func Button(text string) *ButtonBuilder {
    return &ButtonBuilder{spec: ButtonSpec{Text: text}}
}
func (b *ButtonBuilder) Primary() *ButtonBuilder {
    b.spec.Variant = PrimaryVariant
    return b
}
func (b *ButtonBuilder) OnClick(fn func()) *ButtonBuilder {
    b.spec.OnClick = fn
    return b
}
func (b *ButtonBuilder) Build() (Node, error) {
    return Node{Spec: b.spec}, nil // full semantic checks at tree validation
}
```

To permit external application components without opening all internal spec types, implement their `Build` by composing root widgets, or expose a narrow explicit custom-mount spec constructor when GoGPU-specific behavior is needed (e.g. log scrolling). A custom mount hook must own cleanup and execute on the UI thread. Do not add a generic map of widget properties to the native API. Shared fluent helpers must return the concrete builder type; embedding a base builder whose methods return the base pointer breaks chaining. Prefer small explicit methods or internal generic helpers over reflection, code generation or a deep inheritance simulation. Constructors and method names must not collide with Go type names.

### Native layout example

```go
view := yui.Window("DV Split").Size(800, 500).Theme(yui.Fluent).
    Padding(16).Gap(12).Children(
        components.FilePicker("Source video").Bind(source).
            DragDrop(true).Accept("avi", "mpeg", "mpg", "m2t"),
        components.DirectoryPicker("Output directory").Bind(destination),
        yui.TextField("Filename format").Bind(filename),
        components.JobActions(job).Simulation(true).Cancel(true),
        components.JobProgress(job),
        components.LogPreview(job).Lines(5).Viewer(true).Grow(1),
        components.StatusBar(job),
    )
```

Container methods: `Children(...Component)`, `Padding(int)`, `Gap(int)`, `Grow(float64)` where applicable. Widget-specific methods: `Bind(*Value[string])` for text, `Bind(*Value[bool])` for checkbox, `Bind(*Value[float64])` for progress, `OnClick(func())` for buttons. Use separate typed methods for callbacks, validation and dynamic enabled/visible state. Do not allow arbitrary properties or a CSS interpreter. Delegate layouts and styling to GoGPU.

### Optional wire format (later release)

Retain the v1.0 YAML/JSON vocabulary with explicit `type`, `children`, `bind`, `action`, `job` fields and independent schema version 1. Strict decoder rejects duplicate/unknown keys, aliases, tags, multiple documents and unknown versions; JSON-compatible scalar semantics. JSON Schema 2020-12 with closed discriminated definitions; semantic validation resolves IDs and checks types. Default limits: 1 MiB, depth 64, 10,000 nodes, bounded strings, no external includes/schema resolution. Build a validated tree before replacing an active UI. Native code does not incur these parser dependencies or string registries.

## 8. Public Go API

```go
import yui "github.com/archeopternix/goyui"

name := yui.NewValue("")
return yui.Window("Example").Size(640, 400).Children(
    yui.TextField("Name").Bind(name),
    yui.Button("Clear").OnClick(func() { name.Set("") }),
).Run()
```

Proposed signatures (not implemented):

```go
func NewValue[T any](initial T) *Value[T]
func (v *Value[T]) Get() T
func (v *Value[T]) Set(value T)
func Window(title string) *WindowBuilder
func (w *WindowBuilder) Size(width, height int) *WindowBuilder
func (w *WindowBuilder) Children(children ...Component) *WindowBuilder
func (w *WindowBuilder) Run() error
func (w *WindowBuilder) OnClose(guard func() bool) *WindowBuilder
func Column() *ColumnBuilder
func Row() *RowBuilder
func Grid(columns int) *GridBuilder
func TextField(label string) *TextFieldBuilder
func (b *TextFieldBuilder) Bind(v *Value[string]) *TextFieldBuilder
func Button(text string) *ButtonBuilder
func (b *ButtonBuilder) OnClick(fn func()) *ButtonBuilder
```

`WindowBuilder.Run` is convenience for constructing an app, validating, mounting and running the event loop. Advanced lifecycle can use `New(opts ...Option) *App`, `(*App).RunWindow(*WindowBuilder) error`, and `(*App).Close() error`. No globals. Validate before native allocation; propagate errors rather than panic. A close guard is short and non-blocking; asynchronous confirmation defers closure and requests it again after completion. Support `fs.FS` explicitly for resources. Native MVP needs no `LoadYAML`, `LoadJSON`, `Bind(name, ...)` or action registry.

Go methods cannot declare independent type parameters. Use generic free constructors (`NewValue[T]`, later `declarative.Bind[T]`) and concrete widget binding methods. Generic list builders can use a parameterized receiver where appropriate, but avoid general-purpose generics when concrete types suffice.

### Reusable composition

```go
func conversionControls(job *components.Job) yui.Component {
    return yui.Column().Gap(12).Children(
        components.JobActions(job).Cancel(true),
        components.JobProgress(job),
        components.LogPreview(job).Lines(5).Viewer(true),
    )
}
```

Ordinary Go functions, loops and conditionals build static trees. Dynamic visibility uses bindings; do not rebuild whole windows on every state change. Optional serialization later uses a per-app registry, resolved at load time, not an alternate renderer.

## 9. Binding and state management

`Value[T]` is a thread-safe observable value. `Get` returns a snapshot; for reference types, callers must use immutable values or copy explicitly. Avoid arbitrary map/slice mutation through shared references. Internally use a mutex and subscriber IDs; notify outside locks. Use backend signals on the UI thread, not directly from worker goroutines. Coalesce frequent updates to the latest value and preserve ordering where necessary. Unsubscribe on widget disposal. Do not hold locks while calling user callbacks.

Supported v1 binding types: string, bool, int, float64, explicitly typed option list and selected key. Add date/decimal support after the base contract stabilizes. Use explicit type switches or typed adapters, not reflection. Wrong native binding type is a compile-time error; optional wire adapters report mismatches at load time. Text fields are two-way; labels and progress indicators read-only. Prevent feedback loops by avoiding re-emission of UI-originated updates; equality for supported scalar values is explicit. Progress uses 0..1, with separate indeterminate state.

Provide a dispatcher abstraction only at the backend boundary. One pending wake-up per batch of updates; do not enqueue a callback per media frame. Never drop terminal job state or errors. For application callbacks document UI vs worker execution context.

## 10. Actions and background jobs

Synchronous actions must be short and run on the UI thread. An explicit asynchronous callback or Job executes on a worker goroutine with a cancellable context and reports errors via the app's error handler. Do not allow unbounded concurrent calls. Job components extend the core with simulation, progress, logging and close guards.

```go
// Package components; proposed contracts.
type JobMode uint8
const (
    Execute JobMode = iota
    Simulate
)
type JobFunc func(context.Context, *Job) error
func NewJob(name string, fn JobFunc) *Job
func (j *Job) CanClose() bool
func (j *Job) Mode() JobMode
func (j *Job) Simulation() bool
func (j *Job) Progress(value float64)
func (j *Job) Status(text string)
func (j *Job) Logger() *slog.Logger
func (j *Job) LogWriter() io.Writer
```

States: idle → running → succeeded/failed; running → cancelling → cancelled (or failed if cleanup fails). Only one active run per Job instance by default. Snapshot inputs before starting or disable relevant fields during the run. Do not allow a second execution while cancelling. Preserve context cancellation and cleanup errors; never mark a failed cleanup as successful cancellation. Completion must be delivered exactly once. Recovering a panic at a worker boundary is optional only if reported clearly and the app can safely continue; do not silently swallow failures.

Job options should allow application-owned log files and results. Expose `Idle() *goyui.Value[bool]` for enablement and a read-only status/progress snapshot; application code must not mutate library-owned state. A job handle owns at most one active run; reset per-run state and log resources before dispatch. `CanClose()` returns false while running or cancelling and never waits on the worker. Do not bake dvsplit-specific output naming or file collision semantics into the library. Provide generic cancellation, not forced goroutine termination. Close guard asks for confirmation or blocks until the user cancels and the job has completed; keep UI responsive. Establish policy for shutdown timeout without claiming that Go can forcibly stop a goroutine.

## 11. Widget catalog

| Priority | Widgets / components |
|---|---|
| P0 | label, button, textfield, checkbox, combobox, textarea, progressbar, panel, row, column, grid, separator, scroll |
| P0 application components | filepicker, directorypicker, jobactions, jobprogress, logpreview, logviewer, statusbar, close guard, error dialog |
| P1 | radio, slider, spinner, tabs, split pane, toolbar, menu, list, table, tree, image, message dialog |
| P2 | date/decimal fields, rich form validation, sorting/filtering, virtualized large tables, reusable fragments, internationalization |

P0 is the dvsplit MVP, not a promise that every listed native control already exists in GoGPU. Implement only required adapters first. Map semantic variants such as primary/secondary/destructive to the backend theme. Verify focus traversal, keyboard shortcuts, clipboard, high DPI and text measurement. Prefer backend accessibility; document unsupported features.

### Custom widgets and optional registry

Native components compose directly through the `Component` interface. No registry lookup is required for native construction. All published built-in and external widgets use the shared metadata contract and may be explicitly registered for discovery and declarative use. Backend-specific mounts use the public extension constructor and disposal contract defined in section 25. No dynamic plugin loading.

## 12. Reusable desktop components

### File and directory picker

Bind a path string, optional filters and selection mode. Native dialogs where supported; cancel leaves prior state intact. Drag/drop uses the same validation path as dialog selection. Normalize extension filters case-insensitively; distinguish file vs directory. Do not rely on filename extension for security or format detection. Application services validate existence, readability, output safety and overwrite policies. Multiple files can be a later typed list binding. Keep Windows Unicode paths working. Avoid shell invocation.

### Log preview and viewer

Keep a bounded ring buffer of the last N lines (default five). Stream full logs to a file without retaining them in memory. Use synchronization for concurrent writes; support partial writes, CRLF and UTF-8 boundaries. The full viewer opens a scrollable window/panel with bounded paging, tail-follow mode and clipboard copy. Preserve the existing dvsplit viewer behavior rather than replacing it with an unbounded textarea. Reading should occur off the UI thread; cancel outstanding reads when closed. Long lines and huge logs need explicit size limits. Copy-all must preserve existing functionality for ordinary files; for oversized files warn or offer bounded export rather than silently truncating. File rotation/truncation and I/O errors must be handled or clearly reported. Application-owned log creation and naming remain configurable. Do not launch an external browser for basic log viewing.

### Settings and dialogs

Optional typed preferences with explicit persistence path, atomic replacement and versioning. Do not save secrets or arbitrary bindings by default. Settings persistence is P1 unless required by current dvsplit behavior. Standard error, confirmation and information dialogs use native/backend primitives. Never block a worker on a UI lock.

## 13. Forms and validation

Support required, length, range, enum and named validators, with application-registered validation for business rules. Validate on submit and optionally on change. Show inline errors and preserve entered values. Bind field IDs explicitly; do not implicitly reflect over application structs. Future `GetValues` / `SetValues` use JSON-compatible whitelisted bindings only, with atomic validation before applying a batch. Decimal money should use a dedicated exact decimal type, not float64. Date handling should be explicit and locale-aware.

```go
view := yui.Window("Customer Master Data").Size(900, 600).Children(
    yui.Grid(2).Gap(8).Children(
        yui.TextField("Customer Number").Bind(number).ReadOnly(true),
        yui.TextField("Company Name").Bind(name).Required(),
        yui.ComboBox("Country", countries).Bind(country),
        yui.TextField("Email").Bind(email).Validate(yui.Email),
    ),
    yui.Button("Save").Primary().OnClick(save),
)
```

This illustrates P1 form vocabulary. Validation must run before save; the sample `save` callback is responsible for invoking form validation until a dedicated Form component is available. Do not promise that P0 implements all methods.

## 14. AI-generated GUI documents

Deferred to the AI-runtime release: a trusted host supplies a schema and allowed widget/action/binding manifest to an AI agent; the agent returns JSON, the host validates and renders it. YAML is for humans; JSON is preferred for structured model outputs. No eval, shell execution, arbitrary file access, reflection-based method dispatch or automatic network requests. Actions are registered explicitly, scoped by host policy and invoked only after applicable authorization and user interaction. A valid document is not a permission grant. Sensitive values are excluded from schema export and value export by default. Limit resource usage and reject unknown action IDs. Dynamic replacement must be transactional and dispose subscriptions and resources. Hot reload is developer opt-in; production documents are embedded or explicitly trusted.

## 15. dvsplit baseline and migration

The preceding conversation inspected GitHub commit `8fa823a814af4f3f4e03c63216d05cfced0a1a0f` of [archeopternix/dvsplit](https://github.com/archeopternix/dvsplit). Physical line counts include comments and blank lines, not dependencies or test files. This is a fixed historical snapshot, not a fresh repository audit.

| File | Current physical lines | Responsibility |
|---|---:|---|
| [gui.go](https://github.com/archeopternix/dvsplit/blob/8fa823a814af4f3f4e03c63216d05cfced0a1a0f/internal/gui/gui.go) | 462 | Window, widgets, events, drag/drop, state, cancellation |
| [logviewer.go](https://github.com/archeopternix/dvsplit/blob/8fa823a814af4f3f4e03c63216d05cfced0a1a0f/internal/gui/logviewer.go) | 326 | Paging, scrolling, clipboard, log preview |
| [run.go](https://github.com/archeopternix/dvsplit/blob/8fa823a814af4f3f4e03c63216d05cfced0a1a0f/internal/gui/run.go) | 209 | Run updates, logging, execution |
| close_windows.go | 59 | Windows close interception |
| close_other.go | 10 | Other platform close handling |
| doc.go | 58 | Package documentation |
| **Total** | **1,124** | **1,066 excluding doc.go** |

### Estimated target

| Scenario | Application-specific physical lines | Reduction from baseline |
|---|---:|---:|
| Current GUI package | 1,124 Go | — |
| Previous YAML design | 135 Go + 92 YAML = 227 | 79.8% combined |
| Fluent Go with reusable components | approx. 185 Go | 83.5% |

Target is below 200 Go lines with feature parity; no YAML. These are engineering estimates, not measured migration results. The historical baseline excludes the command entry point; compare equivalent scope after migration and report that entry point separately or include it on both sides. Do not claim reduction of the entire application without measuring the entire repository. Code transferred into GoYUI is not eliminated globally.

### Target integration sketch

```go
package main

import (
    "context"
    "log"

    yui "github.com/archeopternix/goyui"
    "github.com/archeopternix/goyui/components"
)

func main() {
    if err := run(); err != nil { log.Fatal(err) }
}

func run() error {
    source := yui.NewValue("")
    destination := yui.NewValue("")
    filename := yui.NewValue("<name>_0000")
    job := components.NewJob("Split", func(ctx context.Context, job *components.Job) error {
        return executeSplit(ctx, source.Get(), destination.Get(), filename.Get(), job)
    })
    return yui.Window("DV Split").Size(800, 500).Theme(yui.Fluent).
        Padding(16).Gap(12).OnClose(job.CanClose).Children(
            components.FilePicker("Source video").Bind(source).
                Accept("avi", "mpeg", "mpg", "m2t").DragDrop(true).
                EnabledWhen(job.Idle()),
            components.DirectoryPicker("Output directory").Bind(destination).
                EnabledWhen(job.Idle()),
            yui.TextField("Filename format").Bind(filename).
                EnabledWhen(job.Idle()),
            components.JobActions(job).Simulation(true).Cancel(true),
            components.JobProgress(job),
            components.LogPreview(job).Lines(5).Viewer(true).Grow(1),
            components.StatusBar(job),
        ).Run()
}
```

`executeSplit` is application-owned and calls the existing scan/split service, never an external CLI. `Idle() *yui.Value[bool]` represents availability (true in all non-active states). Input controls must be locked before worker start; programmatic mutation must also be prevented or use an explicit UI-thread snapshot. Production code should capture one consistent settings snapshot before dispatch. Preserve actual defaults, every existing option, validation, status/results, progress, log naming, output preflight, exact scene boundaries, lossless export, cancellation and cleanup errors. The sample is not a complete parity implementation.

Migration steps:
1. Reinspect repository and record commit, file counts and all GUI behaviors, including platform differences and defaults.
2. Implement core and P0 components in GoYUI, extracting reusable logic only where ownership/licensing permits.
3. Create a separate migration branch. Retain old GUI until new one builds and is manually verified.
4. Add fluent view in `cmd/dvsplit-gui/main.go` and minimal application adapter `split.go`. Preserve shared internal/app API.
5. Compare simulation and actual split on representative DV/HDV inputs; verify no files generated during simulation except existing intended logs; compare output metadata and exact frame ranges.
6. Exercise drag/drop, picker cancel, naming, invalid destinations, collisions, cancellation, close guard and large logs.
7. Remove superseded `internal/gui` only after parity. Report physical/nonblank/noncomment Go lines using identical scope and method.

## 16. Roadmap and effort

Specification revision v1.4 is distinct from library release numbers.

| Phase | Deliverable | Estimate person-days |
|---|---|---:|
| 0 | Backend feasibility spike | 2–3 |
| 1 | Typed builders, layout, mount lifecycle | 3–5 |
| 2 | State, bindings, dispatch and callbacks | 2–3 |
| 3 | Jobs, pickers, log viewer, close guard | 5–8 |
| 4 | Examples, dvsplit migration and Windows QA | 3–5 |
| **Native library v1.0** | **Fluent MVP** | **15–24** |
| Library v1.1 | Optional YAML/JSON adapters, registry, schema and CLI | +7–12 (core scope) |
| Library v1.1 optional tooling | YAML-to-Go generator and broader diagnostics/hardening | +3–5 |
| Library v1.2 | Dynamic AI documents, policy, transactional reload | Separate estimate |
| Extension contract and standardized docs | Sections 25–29 | +4–8 |
| Developer Widget Package Manager | Sections 30–36, after stable extension contract | +8–15 |
| **Full specified scope (excluding dynamic AI runtime)** | **Native, adapters, extensions and package manager** | **37–63.5** |

P1 forms, additional data widgets, settings and broader platform support are incremental; do not assume all are included in the MVP estimate. Earlier 24–36 PT estimate was for a serialization-first scope. New figures are planning hypotheses; robust log paging, GoGPU gaps and platform QA can increase them. Prioritize a verified Windows MVP.

### Estimated native shared library size

| Module | Go lines |
|---|---:|
| Typed specs, builders, mount and widget adapters | 900–1,500 |
| Binding and dispatch | 250–400 |
| Actions/jobs | 300–500 |
| Log components | 250–400 |
| Pickers and drop | 200–350 |
| Window lifecycle | 150–250 |
| Validation/errors | 150–250 |
| **Total** | **2,200–3,650** |

Excludes tests, examples, documentation and later wire adapters. At 939 lines saved per dvsplit-like app, arithmetic break-even is roughly 3–4 apps, before integration overhead and variation. Allow 4–6 in practical planning. No financial ROI claim. Potential GUI savings for similar projects remain unmeasured estimates: pcdgopng 70–90%, dvcapture-go 65–85%, md_docparser 75–90%, data-centric applications 60–80%.

## 17. Verification and acceptance criteria

Follow the user's compile-first Go workflow: do not add new automated test files unless explicitly requested; existing tests may be run. The scenarios below are acceptance/manual QA requirements, not authorization to create a test suite. For production release, automated coverage is recommended as a separately approved task.

| Scenario | Expected result |
|---|---|
| Fluent nested layouts and reusable components | Same runtime tree and independent mounts |
| Invalid dimensions, nil child, duplicate ID or cycle | Validation error before window creation |
| Wrong binding type or widget method | Compile-time rejection (native API) |
| Later adapter: valid YAML/JSON vs Fluent | Equivalent resolved tree and behavior |
| Later adapter: unknown keys, missing IDs, aliases, excessive depth | Rejected with useful path and limits |
| Edit input and programmatic Set | Bidirectional state without feedback loop |
| High-frequency worker updates | Responsive UI; bounded pending work |
| Start twice / cancel / cleanup failure | Deterministic state; cleanup error retained |
| Close while running | Guard works, no orphaned worker |
| File selection and drop | Same validation; cancelled dialog preserves value |
| Large log / UTF-8 / long line | Bounded memory and correct paging |
| Close viewer during read | No stale UI updates or leaked subscriptions |
| DV and HDV scan/split | Parity with existing engine; no media changes |
| Keyboard, DPI, theme | Usable on verified target platform |
| CGO disabled build | Single executable; no external application dependency |

Commands (adapt actual package paths and toolchain):

```sh
gofmt -w .
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build -o bin/filejob ./examples/filejob
```

Windows PowerShell: `$env:CGO_ENABLED = '0'` followed by the same Go commands. Use `go fix` only when explicitly desired and review its changes. Check module dependencies and actual platform build tags. Cross-compilation is not runtime verification. Record OS, driver/backend, module versions, observed errors and measured memory behavior for log workloads. Do not claim a completed build or QA without executing it.

## 18. Codex implementation instructions

- Read this specification and the actual pinned GoGPU sources first. Produce a short backend capability matrix and identify blockers before implementing unsupported adapters.
- Implement in small coherent commits: typed model/builders; backend; values; actions; reusable components; examples; dvsplit migration in a separate repository branch.
- Keep functions focused and idiomatic. Avoid speculative abstractions, unnecessary interfaces, repetitive wrappers and overly long methods. Use standard library and modern supported Go language features.
- Use context for worker cancellation, `%w` for meaningful error wrapping, `slog` for operational logs, and explicit ownership for files/subscriptions.
- No CGO, external application calls in deployed applications, runtime reflection in owned code, or global mutable state. The developer-only package manager may invoke the approved Go toolchain using explicit arguments. Do not invent GoGPU APIs or silently bypass unsupported behavior.
- Provide MIT license, README quickstart, fluent API reference, `.gitignore`, and VS Code launch configuration. Document actual supported platforms and dependency versions.
- Run gofmt and build verification after each implementation phase. Preserve existing behavior. Do not change dvsplit engine code solely to satisfy a GUI line target.
- Report completed and incomplete items, deviations, blockers, before/after line counts, and verification results. Do not count estimates as achieved results.

## 19. Open decisions and risks

1. Exact GoGPU versions, native dialog support, dispatcher, signal ownership, accessibility and platform close callbacks require spike verification.
2. Determine which existing GoGPU builders can be directly reused and how advanced component mounting and cleanup work.
3. Choose log-file ownership contract after inspecting dvsplit's existing run logging; preserve cleanup semantics and naming.
4. Confirm whether Go 1.27 is available in the implementation environment; pin a supported toolchain otherwise.
5. Validate proposed naming (`goyui`) and module path availability before publishing. The repository has not been created by this specification.
6. Keep high-level components optional to avoid turning the library into a mandatory application architecture.
7. The Fluent API and deferred YAML vocabulary are proposed, not compiled or implemented. The source baseline is from the prior GitHub inspection, not revalidated for this document.

**Native release definition of done:** A documented, pure-Go, Windows-verified native Fluent runtime with working typed bindings and reusable job/file/log components, capable of replacing dvsplit's GUI without loss of behavior. Code reduction is measured after migration; maintainability and correctness take precedence over a numerical target.


## 20. Schema architecture and single source of truth

The optional wire interface uses JSON Schema Draft 2020-12 for both JSON and a restricted YAML 1.2 subset. Do not design a new schema language. The native runtime is not a JSON object tree: it contains typed values and direct callbacks. The wire model is a distinct serializable representation. Both converge at validated typed runtime specs and one mounting implementation.

Use a small public metadata package (`widgetspec`) and explicit per-package descriptors as the authoritative source for serializable widget names, properties, constraints and documentation. Add it during native MVP development, even before the optional adapters ship. It must not import GoGPU, the root runtime, YAML or the validator. Native-only methods and callbacks are explicitly marked or omitted from the wire catalog. Do not infer schemas from arbitrary Go methods or use runtime reflection. Keep handwritten complex binding methods and component lifecycle logic; generate repetitive setters only where their mapping is unambiguous. A generator must not overwrite handwritten source.

```mermaid
flowchart TD
  S[Explicit widget metadata] --> G[Deterministic build-time generator]
  G --> F[Optional generated fluent setters]
  G --> J[JSON Schema 2020-12]
  G --> D[Typed wire decoder and dispatch]
  G --> H[Widget documentation and discovery]
  Y[YAML or JSON] --> V[Strict parsing and schema validation]
  J --> V
  V --> R[Semantic resolution and authorization]
  D --> R
  R --> M[Typed runtime model]
  N[Native Fluent API] --> M
  F --> N
  M --> B[Shared mount and GoGPU backend]
```

### 20.1 Metadata contract (baseline; extended by section 26)

Proposed types; actual implementation may simplify names but must preserve semantics. Use tagged concrete constraints, explicit optional values and exact integer limits where appropriate. Avoid a general expression language.

```go
type PropertyType string

const (
    String PropertyType = "string"
    Boolean PropertyType = "boolean"
    Integer PropertyType = "integer"
    Number PropertyType = "number"
    Array PropertyType = "array"
    Object PropertyType = "object"
)

type PropertySpec struct {
    Name string
    GoName string
    Type PropertyType
    Description string
    Required bool
    Enum []string
    Minimum *int64
    Maximum *int64
    RefKind string // binding, action, job, validator, or empty
    BindingType string // string, bool, etc., when applicable
    Deprecated string
}

type WidgetSpec struct {
    Name string
    Description string
    Properties []PropertySpec
    Container bool
    Since string
}
```

Example catalog entry (illustrative, not a pre-existing API):

```go
func ButtonSpec() WidgetSpec {
    return WidgetSpec{
        Name: "button", Description: "Interactive action button", Since: "1",
        Properties: []PropertySpec{
            {Name: "text", GoName: "Text", Type: String, Required: true},
            {Name: "action", Type: String, Required: true, RefKind: "action"},
            {Name: "style", Type: String, Enum: []string{"primary", "secondary", "danger"}},
            {Name: "disabled", GoName: "Disabled", Type: Boolean},
        },
    }
}
```

Extend the catalog with typed array item definitions, object definitions, string length/pattern, numeric constraints, defaults and required/optional reference kinds as concrete needs arise. Default values are applied by the shared normalization layer, not by JSON Schema validation (which does not mutate instances). Return fresh catalog values or immutable copies rather than mutable global singleton state. Validate the catalog itself: unique names and property names, legal types, valid constraints, no conflicting definitions, safe generated identifiers, valid references and no unintended recursion. The recursive child relationship is explicit.

### 20.2 Build-time generator

Use `text/template`, `encoding/json`, `go/format`, and ordinary typed Go data. A small command `cmd/yui-gen` generates schema, documentation, typed wire dispatch and selected boilerplate setters. It is a developer tool, never invoked from the deployed application. Use `//go:generate go run ./cmd/yui-gen` at the repository root, with paths relative to that directory. Generated source carries `// Code generated ... DO NOT EDIT.`; deterministic ordering, no timestamps or machine-specific paths. Write atomically, avoid replacing unchanged files, and offer `-check` to compare generated output against committed artifacts without writing. Reject unsupported metadata instead of silently generating weak schemas. Build with the native API first; generated code must compile with the pinned Go toolchain.

Schema artifacts include `$schema`, stable `$id`, document version, title, descriptions, `$defs`, discriminated `oneOf` widget types and strict properties. The root schema and per-widget documentation are versioned together. Wire versions are independent from library and specification revisions. New incompatible wire changes require a new version and explicit migration; unknown versions fail closed. Backward-compatible additions must not change existing meanings.

## 21. Wire schema and IDE integration

Example file `dvsplit.ui.yaml` (canonical explicit `type` syntax; this example is a small form rather than full dvsplit):

```yaml
# yaml-language-server: $schema=./goyui-v1.schema.json
version: 1
window:
  title: DV Split
  width: 800
  height: 500
  children:
    - type: textfield
      label: Filename format
      bind: filename
    - type: button
      text: Start
      action: execute
      style: primary
```

Minimal valid schema illustrating the generator output, not the complete production widget catalog:

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "title": "GoYUI wire document v1",
  "type": "object",
  "required": ["version", "window"],
  "additionalProperties": false,
  "properties": {
    "version": {"const": 1},
    "window": {"$ref": "#/$defs/window"}
  },
  "$defs": {
    "window": {
      "type": "object",
      "required": ["title", "children"],
      "additionalProperties": false,
      "properties": {
        "title": {"type": "string"},
        "width": {"type": "integer", "minimum": 100},
        "height": {"type": "integer", "minimum": 100},
        "children": {"type": "array", "items": {"$ref": "#/$defs/widget"}}
      }
    },
    "widget": {
      "oneOf": [
        {"$ref": "#/$defs/button"},
        {"$ref": "#/$defs/textfield"},
        {"$ref": "#/$defs/column"}
      ]
    },
    "button": {
      "type": "object",
      "required": ["type", "text", "action"],
      "additionalProperties": false,
      "properties": {
        "type": {"const": "button"},
        "text": {"type": "string"},
        "action": {"type": "string", "minLength": 1},
        "style": {"enum": ["primary", "secondary", "danger"]},
        "disabled": {"type": "boolean"}
      }
    },
    "textfield": {
      "type": "object",
      "required": ["type", "bind"],
      "additionalProperties": false,
      "properties": {
        "type": {"const": "textfield"},
        "label": {"type": "string"},
        "bind": {"type": "string", "minLength": 1},
        "readonly": {"type": "boolean"}
      }
    },
    "column": {
      "type": "object",
      "required": ["type", "children"],
      "additionalProperties": false,
      "properties": {
        "type": {"const": "column"},
        "gap": {"type": "integer", "minimum": 0},
        "children": {"type": "array", "items": {"$ref": "#/$defs/widget"}}
      }
    }
  }
}
```

Production schema must include every released wire-capable component, including jobs and file/log components, common IDs, layout constraints and recursive containers. Use per-widget flattened properties or `unevaluatedProperties: false` with composition; avoid incorrect `additionalProperties: false` across `allOf` branches. Never allow arbitrary properties just to simplify parsing. A button containing `accept` fails validation. A valid action string is not proof that the action exists or is authorized.

Use Red Hat's YAML extension for VS Code, with the local schema comment above or workspace settings:

```json
{
  "yaml.schemas": {
    "./schema/goyui-v1.schema.json": ["**/*.ui.yaml", "**/*.ui.yml"]
  }
}
```

Provide a separate JSON file association if needed. IDE diagnostics, completion, hover descriptions and enums require no custom IDE extension. IDE schema support may differ from the runtime validator; runtime validation remains authoritative. Document offline local schema use, especially for enterprise environments. Reference documentation: https://json-schema.org/draft/2020-12 and https://github.com/redhat-developer/vscode-yaml.

## 22. Strict parsing, validation and diagnostics

### 22.1 Four validation stages

| Stage | Responsibility | Failure behavior |
|---|---|---|
| 1. Syntax and normalization | Strict YAML/JSON, JSON-compatible values, resource limits | Reject before schema validation |
| 2. Structural schema | Widget types, properties, required fields, types, enums, ranges | Return path-aware diagnostics |
| 3. Semantic resolution | Unique IDs, known actions/bindings/jobs, matching binding types, cross-field rules | Reject before mounting |
| 4. Runtime policy and capabilities | Permission, resource scopes, supported backend features | Reject unsupported or unauthorized operations; recheck action permissions at invocation |

Use `go.yaml.in/yaml/v3` (evaluate v4 before pinning) and `github.com/santhosh-tekuri/jsonschema/v6`. Compile the embedded schema once per validator instance and reuse it. Use `encoding/json` for schema generation and export. Keep these dependencies behind `declarative`; the Fluent-only executable must not import YAML or the schema validator transitively. A build-time generator may import metadata and standard libraries without linking into applications. Pin module versions and verify actual upstream APIs before implementation; this revision does not run a dependency or compatibility audit.

### 22.2 Strict input profile

- Accept one document only, UTF-8, string mapping keys, sequences, objects, null, booleans, strings and finite JSON-compatible numbers. Reject duplicate mapping keys and duplicate JSON object keys before materializing maps; `encoding/json.Unmarshal` alone is not sufficient.
- Reject YAML aliases, anchors, merge keys, custom tags and non-string mapping keys in v1. Do not silently stringify keys or interpret timestamps as Go `time.Time`; require explicitly quoted date strings. Define allowed numeric lexical forms and reject non-finite numbers, overflow and unsupported YAML-specific number forms. Preserve exact integer and decimal semantics through JSON number tokens; do not normalize everything to float64.
- Use `yaml.Node` for traversal, source positions and explicit tag checks, not a blind YAML-to-map conversion. Decode again to check EOF, and reject trailing documents. JSON token traversal provides duplicate detection and source offsets. Validate normalized data against the schema; decode into typed wire specs only after success.
- Suggested configurable limits for trusted local defaults: 1 MiB source, depth 32, 2,000 widget nodes, 20,000 total syntax nodes, 64 KiB per scalar and at most 100 reported diagnostics. Enforce byte limits before parsing and bound depth/node traversal; assess parser behavior on deeply nested input in the feasibility spike. These are proposed limits, not measured safe thresholds.
- Never fetch remote schema references at runtime. Embed a complete local schema and explicitly deny unexpected external resource loading; use only known in-memory resources. Do not accept user-supplied schemas in v1. No file/network operations during document parsing, except explicitly authorized source loading by the host.

### 22.3 Proposed implementation boundary

```go
// declarative package; signatures are proposed.
type Validator struct {
    schema *jsonschema.Schema
    limits Limits
}

func NewValidator(limits Limits) (*Validator, error)
func (v *Validator) ParseYAML(source string, data []byte) (*Document, []Diagnostic)
func (v *Validator) ParseJSON(source string, data []byte) (*Document, []Diagnostic)
func (d *Document) Resolve(registry *Registry, policy Policy) (yui.Component, []Diagnostic)
```

All error diagnostics prevent returning a mountable component. A warning may accompany a valid result. The application owns the registry and policy; no global singleton. Registry entries are explicit typed adapters (e.g. `RegisterString`, `RegisterBool`, `RegisterAction`, `RegisterJob`) or generic free functions, not generic methods on a non-generic receiver. Resolve each wire reference to the correct typed native value and callback. No `reflect`, dynamic method invocation, eval or execution of data as code. A host may register a subset of catalog capabilities. Schema export must not contain actual field values, secrets or callbacks. Registry manifests may expose IDs and expected types when authorized.

Illustrative schema compilation using the proposed validator dependency (verify API against pinned release):

```go
func compileSchema(data []byte) (*jsonschema.Schema, error) {
    doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
    if err != nil { return nil, fmt.Errorf("decode schema: %w", err) }
    c := jsonschema.NewCompiler()
    const id = "https://goyui.invalid/schema/v1.json"
    if err := c.AddResource(id, doc); err != nil { return nil, err }
    // Configure the pinned compiler to reject all unexpected external loads.
    return c.Compile(id)
}
```

The example is intentionally not a complete secure implementation: configure the compiler's deny-by-default loader, meta-schema handling and local reference policy before use. Validate once against the compiled schema after strict normalization. Never partially mount a failed document. Reuse shared native semantic checks, then mount on the UI thread; dynamic replacement must preserve the previous view on failure and dispose subscriptions on successful replacement.

### 22.4 Diagnostics

```go
type Diagnostic struct {
    File string `json:"file"`
    Line int `json:"line"`
    Column int `json:"column"`
    Path string `json:"path"`
    Code string `json:"code"`
    Message string `json:"message"`
    Severity string `json:"severity"`
}
```

Use one-based line and column, zero for unavailable positions, and RFC 6901 JSON Pointer paths with proper escaping. Build a pointer-to-position index from the YAML syntax tree and JSON token offsets. Map missing properties to the containing object, unknown keys to their key positions and invalid values to their value positions. For `oneOf` failures, prefer the branch selected by `type` and suppress misleading failures from unrelated widget types. Sort diagnostics by location and code, cap cascades, and avoid logging sensitive raw values. Stable machine-readable codes: `E001` unknown property, `E002` invalid type, `E003` missing required property, `E004` duplicate key, `E012` unknown action, `E013` unknown binding, `E014` binding type mismatch, `E015` duplicate ID, `E020` unauthorized capability, `E021` unsupported backend capability, `E030` resource limit, `W003` deprecated property. Example: `dvsplit.ui.yaml:18:5 E001 /window/children/1/accept: property is not supported by button`.

## 23. Developer CLI and YAML-to-Go generation

The optional `cmd/goyui` executable is a developer tool, not a runtime dependency. Use standard-library flags and straightforward subcommand dispatch. Proposed commands:

```sh
goyui validate dvsplit.ui.yaml
goyui validate ./ui/ --format json
goyui validate main.ui.yaml --manifest bindings.json
goyui schema --output goyui-v1.schema.json
goyui widgets --format json
goyui describe button
goyui convert main.ui.yaml --to json --output main.ui.json
goyui generate main.ui.yaml --to go --output view_gen.go
```

CLI flags should have a documented, consistently implemented ordering. Directory validation scans `.ui.yaml`, `.ui.yml`, `.ui.json` deterministically, without following symlinks by default. Exit 0 for success, 1 for invalid documents, 2 for usage or operational errors; report structural-only validation explicitly when no application manifest is supplied. Semantic and policy checks cannot be fully reproduced from a schema alone. A manifest is a declaration for offline checks, not an authorization grant. `--format json` emits structured diagnostics to stdout and operational messages to stderr. Do not overwrite existing output without explicit permission; use atomic writes. No execution of generated code by the CLI.

### 23.1 Native Go generation

The generator converts validated wire definitions into ordinary typed Fluent Go builders, using explicit mappings rather than reflection. Generated code is formatted with `go/format`, imports only native GoYUI and needed component packages, and never requires a YAML runtime. Callbacks and bindings are supplied explicitly by a typed dependency struct; do not generate executable logic from document strings. Reject unknown or invalid Go identifiers; sanitize and collision-check names, quote strings with `strconv.Quote`, and never interpolate arbitrary code. Shared references must have compatible types. The host supplies concrete values and functions; missing application implementations remain compile-time integration tasks, not silent no-ops.

Example output shape for the sample document (proposed native type names; align with actual v1 API):

```go
// Code generated by goyui. DO NOT EDIT.
package view

import yui "github.com/archeopternix/goyui"

type Dependencies struct {
    Filename *yui.Value[string]
    Execute func()
}

func Build(d Dependencies) yui.Component {
    return yui.Window("DV Split").Size(800, 500).Children(
        yui.TextField("Filename format").Bind(d.Filename),
        yui.Button("Start").Primary().OnClick(d.Execute),
    )
}
```

Use the actual native Window return type if it is not a Component; preserve all supported properties, defaults, ordering and semantics. Unsupported wire capabilities fail generation with a diagnostic; do not emit incomplete code. Generated output may be compiled by the developer as normal Go source. Do not promise reverse conversion of native closures, loops or live state to YAML. Optional YAML-to-JSON conversion is a normalized semantic conversion, not comment-preserving editing.

## 24. Delivery plan and additional acceptance gates

Introduce the metadata contract in the Fluent MVP, without requiring full generator coverage. Deliver schema and strict declarative adapters only after the native backend and dvsplit migration are stable. This preserves the earlier 15–24 person-day MVP estimate as a baseline; allow 1–2 additional person-days if the catalog work cannot be absorbed into the existing builder work.

| Optional adapter workstream | Planning estimate (person-days) |
|---|---:|
| Schema integration and embedded compilation | 0.5–1 |
| Metadata catalog and schema generator | 2–3 |
| Strict parsing, normalization and typed wire dispatch | 2–3 |
| Semantic validation and diagnostics | 1.5–2.5 |
| CLI, IDE example and documentation | 1–2 |
| YAML-to-Go generator | 2–3 |
| Additional security and parity verification | 1–2 |
| **Full optional tooling scope** | **10–16.5** |

This bottom-up estimate replaces the earlier 7–12 day estimate for the full scope; the latter remains a rough core-only planning range. No implementation measurements exist. Dynamic AI runtime and transactional hot reload are separate follow-on work, not included in this estimate.

Acceptance scenarios (manual/compile-first workflow; do not add new automated test files without explicit approval):

| Scenario | Expected result |
|---|---|
| Regenerate twice; run generator check | Identical artifacts and no drift |
| Catalog change | Schema, dispatch, docs and selected builders remain consistent |
| Valid nested YAML and equivalent JSON | Identical typed resolved tree |
| Wrong property, enum, type, range or missing field | Accurate path/location and useful diagnostic |
| Duplicate YAML/JSON key, alias, custom tag, non-string key, second document | Rejected before resolution |
| Excessive depth, size or nodes; external schema reference | Rejected safely; no external fetch |
| Unknown binding/action/job, wrong binding type, duplicate widget ID | Semantic rejection before mount |
| Unauthorized action or backend capability | Rejected; invocation policy rechecked |
| IDE completion and validation | Local schema works without custom extension |
| CLI manifest omitted | Clearly identified structural-only result |
| Generated Go source | gofmt and CGO-disabled build pass in reference integration; no YAML runtime dependency |
| Fluent-only dependency graph | No YAML or JSON Schema validator packages linked |
| Failed dynamic replacement (later release) | Existing view remains valid; no orphan subscriptions |

Run `go generate ./...`, generator check mode, `go build ./...` and `go vet ./...` with the approved toolchain; inspect generated diffs and native dependency graph using `go list -deps` for the Fluent example. Verify the YAML and Fluent variants of dvsplit against identical behavior when the optional adapter is ready. Report actual lines, dependencies, diagnostics and measured results rather than treating estimates as achievements.

**Optional adapter definition of done:** versioned reproducible schema, strict offline parser/validator, explicit typed resolution, useful diagnostics, IDE setup and CLI, with equivalent behavior across native Fluent, YAML and JSON. Code generation is complete only when generated source builds and preserves supported semantics. No changes to the existing dvsplit repository are authorized by this specification alone.


## 25. Public widget extension mechanism

The extension mechanism is a first-class feature of the Fluent MVP. Built-in and third-party widgets use the same public description and registration contract; neither the core repository nor a central switch statement may need modification to add a widget. Native composition remains registry-free. Registration is required for discovery, aggregate documentation/schema, and named wire construction. Go packages are linked at build time; no Go plugins, dynamic libraries, source evaluation, or runtime installation.

### 25.1 Two extension levels

1. Composite: implement `Component.Build()` by composing public GoYUI components. No backend access. This is the preferred approach for forms, job panels and common business controls.
2. Custom rendering: use an explicit public `Custom` constructor, backed by an internal implementation of the sealed `NativeSpec`. Its mount closure captures typed, immutable configuration. External packages need not implement the private `widgetSpec()` method. The native runtime dispatches this single extension node; no per-widget core change is needed.

Illustrative public boundary (verify actual GoGPU widget and context types in the feasibility spike):

```go
type MountContext struct { /* UI-thread dispatcher, theme, services */ }
type Mounted struct {
    Widget widget.Widget // actual GoGPU type, only at backend boundary
    Dispose func()
}
type MountFunc func(*MountContext) (Mounted, error)
func Custom(id string, mount MountFunc) Component
```

A successful custom mount owns its resources until disposal; failed mounts must clean up partial resources. Runtime calls disposal once on unmount or window shutdown. Mount, UI mutations and disposal follow backend thread requirements. Workers use a cancellation context, bounded updates and dispatcher; subscriptions and timers must be released. Mount must not block on file reads or jobs. Container extensions may compose children or use a separately verified backend container adapter; do not silently discard children. Prefer existing GoGPU widgets, input, layout and accessibility APIs.

### 25.2 Typed external builder

```go
// In github.com/example/goyui-imageviewer (illustrative API).
type Builder struct {
    source *yui.Value[string]
    zoom *yui.Value[float64]
    pan bool
}
func New() *Builder { return &Builder{pan: true} }
func (b *Builder) BindSource(v *yui.Value[string]) *Builder {
    b.source = v; return b
}
func (b *Builder) BindZoom(v *yui.Value[float64]) *Builder {
    b.zoom = v; return b
}
func (b *Builder) Pan(v bool) *Builder { b.pan = v; return b }
func (b *Builder) Build() (yui.Node, error) {
    if b.source == nil { return yui.Node{}, errors.New("source is required") }
    cfg := *b // snapshot; observable values are intentionally shared
    return yui.Custom("media.imageviewer", func(ctx *yui.MountContext) (yui.Mounted, error) {
        return mountImage(ctx, cfg)
    }).Build()
}
```

`mountImage` is widget-specific implementation, not a supplied API. The example uses explicit typed methods and no reflection. The proposed signatures are not yet compiled. A composite can use the same metadata and factory without calling Custom.

### 25.3 Registry and package boundaries

Use `widgetspec` for dependency-light metadata; root `goyui` owns native runtime, builders and widget registry; `declarative` owns optional parsing, schema validation and wire reference resolution. Distinguish the widget registry from the host binding/action/job registry. An optional wire factory receives validated properties and a narrow resolver interface, not unrestricted application services. Define these small shared contracts outside the parser to avoid import cycles. Built-in descriptors are registered explicitly by `RegisterBuiltins`; external descriptors use the same registration function. Registration is atomic for a bundle and rejects duplicate IDs, incompatible contract versions and malformed metadata. A frozen snapshot is immutable and is shared by schema, docs, validation and resolution for one application lifecycle. No global mutable registry and no registration via `init()`.

```go
// Illustrative signatures; WireNode/Resolver are neutral contracts.
type WidgetDefinition struct {
    Spec widgetspec.WidgetSpec
    Factory func(WireNode, Resolver) (Component, error)
}
func (r *WidgetRegistry) Register(d WidgetDefinition) error
func (r *WidgetRegistry) Freeze() (*WidgetCatalog, error)
func (r *WidgetRegistry) RegisterAll(ds []WidgetDefinition) error
```

Factory may be nil only for explicitly native-only widgets. Such widgets appear in documentation but are excluded from wire schema and runtime discovery of wire-capable widgets. Separate optional code-generation adapters may be supplied by each widget package; absent adapters must fail YAML-to-Go generation clearly, not block native/wire use. Use typed AST construction or controlled templates, never raw source from GUI documents.

```go
registry := yui.NewWidgetRegistry()
if err := yui.RegisterBuiltins(registry); err != nil { return err }
if err := imageviewer.Register(registry); err != nil { return err }
catalog, err := registry.Freeze()
if err != nil { return err }
// Supply catalog to schema/docs and optional declarative runtime.
```

Native use: `imageviewer.New().BindSource(source).BindZoom(zoom).Pan(true)` can be passed directly to Children without a lookup. Wire use: `type: media.imageviewer` resolves through the catalog. The package's factory calls the same typed builder and Build validation as native callers. Literal values and binding references have distinct representations, with binding types resolved before mount. Do not duplicate mounting logic.

## 26. Standardized metadata and documentation contract

Extend section 20's WidgetSpec in public `widgetspec` (separate from root NativeSpec). The following fields are normative in meaning, not final Go signatures:

| Field | Requirement |
|---|---|
| ID | Stable unique wire identifier; preserve existing unqualified built-in IDs for compatibility; external IDs must be namespaced, preferably reverse-domain or owner-qualified |
| Name, Category, Summary, Description | Required human-readable identity and behavior |
| Version, Since, ContractVersion | Widget SemVer, introduction version, supported extension contract major |
| Package, Constructor | Go import path and public constructor for examples/code generation |
| License, Maintainer, SourceURL | Provenance and license; external package responsible for accuracy |
| Properties | Typed definitions, description, required/default, constraints, literal/reference mode, binding type/direction, Fluent method, since/deprecation |
| Events | Name, description, payload type, callback signature, invocation thread and timing |
| Children | Allowed child types/cardinality, layout behavior |
| Capabilities | Supported platforms, backend features, optional requirements and accessibility |
| Lifecycle | Mount/dispose semantics, state ownership and concurrency constraints |
| Examples | At least one Fluent example, YAML/JSON examples for wire-capable widgets |
| Limitations | Known restrictions, unsupported capabilities, migration notes |
| WireSupported, CodegenSupported | Explicit capability flags; validated against supplied adapters |

Use a typed serializable literal representation for defaults and constraints; distinguish omitted values from zero/false. Every public configurable property and event must be documented. Native-only methods are documented separately and never falsely exported as wire properties. All examples are maintained by the owning widget package. Validate descriptor IDs, types, defaults, constraints, identifiers, event references, supported capabilities and versions before accepting registration. Descriptors are trusted compiled Go code; their data may nevertheless contain errors. Return structured diagnostics; never silently skip an invalid property.

### 26.1 Example external descriptor

```yaml
id: media.imageviewer
name: Image Viewer
category: Media
version: 1.0.0
contractVersion: 1
summary: Display images with zoom and pan.
package: github.com/example/goyui-imageviewer
constructor: New
wireSupported: true
codegenSupported: false
properties:
  - name: source
    type: string
    description: Image file path.
    required: true
    bindingType: string
    bindingDirection: input
    fluentMethod: BindSource
  - name: zoom
    type: number
    description: Zoom factor.
    default: 1.0
    minimum: 0.1
    maximum: 20.0
    bindingType: float64
    fluentMethod: BindZoom
  - name: pan
    type: boolean
    description: Enable image panning.
    default: true
    fluentMethod: Pan
```

This YAML illustrates the exported metadata, not a required authoring file or complete descriptor. The package's explicit Go Spec function remains authoritative; actual Fluent methods must support the documented literal or reference modes (e.g. Source(string) in addition to BindSource if literals are supported). The factory must apply the same defaults and bounds as native builders. Document any native-only binding modes.

### 26.2 Generated documentation standard

Generate a Markdown page per widget with this fixed section order: Overview; Availability and requirements; Installation/registration; Fluent API; Properties (type, default, required, binding and constraints); Events; Children/layout; YAML and JSON examples or native-only notice; Lifecycle/threading; Accessibility; Limitations and migration; Package/version/license/source. Generate a catalog index grouped by category with stable links. Use the same template for built-ins and external widgets. Include short descriptions in JSON Schema and machine-readable catalog JSON for IDEs/AI. API method docs remain Go doc comments; generated reference links to them and does not replace them. Handwritten tutorials are separate and must not be overwritten.

## 27. Extension-aware schema, documentation and tooling

Build the aggregate schema from the frozen application's catalog, not merely the GoYUI built-in list. Generate one discriminated schema definition per wire-capable widget, preserving strict properties, explicit binding alternatives and child constraints. Use collision-safe definition keys and stable ordering. A standalone built-in schema remains useful but must be labeled as such. Export catalog manifest JSON with widget ID, versions, metadata and capabilities only; never export secrets, actual bindings or callbacks. Pin extension versions in go.mod. Catalog export is deterministic for the same package versions and registrations. No network resolution of schema references.

An application-specific CLI or a tiny developer-only Go command imports the desired extensions and registers them explicitly. A generic precompiled `goyui` CLI cannot discover packages that are not linked into it. Provide a shared CLI runner or generation API so an application can expose the same commands without reimplementing them. A metadata-only exported catalog can generate docs/schema and perform structural validation without linking rendering code, but cannot resolve live factories or validate actual host references without an authorized host manifest.

```bash
# Example application-specific tool (developer build only)
go run ./cmd/ui-tool widgets
go run ./cmd/ui-tool describe media.imageviewer
go run ./cmd/ui-tool schema --output schema/app.schema.json
go run ./cmd/ui-tool docs --output docs/widgets/
go run ./cmd/ui-tool catalog --output schema/widgets.json
go run ./cmd/ui-tool validate main.ui.yaml
go run ./cmd/ui-tool generate main.ui.yaml --to go
```

The IDE points to `schema/app.schema.json` for extension-aware completion. A custom widget package can generate its own reference docs via `go generate`; aggregate app artifacts are generated by the host. Require deterministic check mode, stable output names, path sanitization, atomic writes and no overwriting user-authored files. Schema and docs consume the same frozen catalog. Registration of compiled extensions is a host decision, not a permission granted by YAML or AI. Restrict wire factories to host-approved widget IDs and capabilities; validate before construction and recheck action policy at execution. Native plugins are trusted code, not sandboxed code. No arbitrary package import, file access or executable code from document strings.

## 28. Repository and extension author workflow

```text
goyui/
  widgetspec/       # public metadata contract, no GUI/parser dependency
  registry.go       # explicit widget definitions and frozen catalog
  custom.go         # public custom mount constructor
  components/       # reusable built-in components
  declarative/      # optional wire parsing, validation, resolution
  schema/           # schema generation
  docsgen/          # standard documentation generator
  cmd/goyui/        # built-in CLI
  examples/custom-widget/ # external-package integration example
```

External packages own builder, implementation, metadata and optional wire/codegen adapter, examples and generated reference. Author workflow: create package; implement typed builder and composition/custom mount; provide Spec and optional factory; register in host; generate docs/schema; verify native and wire behavior. No core modification. Keep optional wire/codegen dependencies in separate subpackages if needed to preserve Fluent-only dependency graph. Public extension contract uses SemVer and documented deprecation policy; reject incompatible major versions, never silently replace duplicate IDs. New metadata fields are additive where possible; incompatible wire changes require explicit migration.

## 29. Extension delivery and acceptance gates

Introduce public metadata, custom mount/composition boundary, explicit registry and standardized Markdown reference in the Fluent MVP. Add wire factories, aggregate schema and application-specific CLI integration in the optional adapter stage. A second external sample widget must demonstrate genuine independent package development without editing the core. Keep the existing dvsplit migration target unchanged. Incremental planning allowance beyond v1.2: 2–4 person-days native extension/catalog/docs and 2–4 person-days optional wire/tooling integration, total 4–8 additional person-days (29–48.5 overall before any separately identified metadata overhead). Estimates not verified; avoid double counting work already covered by v1.2.

Acceptance scenarios:

- An independent Go package defines a composite widget and a custom GoGPU-backed widget without core modifications; both render via Fluent API.
- Native-only use does not require registration or link optional YAML/schema libraries.
- Registration rejects duplicate IDs, invalid descriptors and incompatible contract major versions; failed batch leaves registry unchanged.
- Built-in and external widget references use identical documentation templates and metadata validation; regenerated artifacts are stable.
- Aggregate schema includes registered wire widgets and excludes native-only/unregistered widgets; IDE completion reflects the application catalog.
- Equivalent Fluent/YAML/JSON views mount via identical builder logic; wrong binding type and unauthorized widget are rejected before mount.
- Missing external code-generation adapter produces explicit diagnostic; no partial source is emitted.
- Closing and replacing views releases external widget subscriptions, goroutines and GPU resources; mount failure cleans up partial resources.
- `go build`, `go vet`, `gofmt`, generator check and CGO-disabled dependency audit succeed with approved toolchain; no new automated test files without explicit instruction.

Open implementation decisions: exact GoGPU mount/lifecycle types and native container support, final neutral wire resolver shape, naming of root WidgetRegistry, and whether a shared docs generator lives in a separate module. These must be settled by a compile-first prototype. All API examples are proposed, not verified implementations. No existing repository has been changed.


## 30. Widget Package Manager: objectives and boundaries

Provide a developer-facing CLI that installs a compatible external widget bundle from a GitHub repository URL or canonical Go module path. Use the existing Go module resolver, checksum database and compiler instead of implementing a separate downloader or dependency solver. An installed package can contribute several widgets, each with its own WidgetSpec, typed builder and optional wire factory. Built-in and installed widgets share the same registry, documentation generator, catalog and schema generator described in sections 25–29.

The initial implementation is strictly **build-time**. An already running native binary cannot acquire new compiled Go methods; installation requires rebuilding and restarting. End users need neither the Go toolchain nor an external widget runtime. A future developer GUI may call the same package management service; runtime self-rebuilding, binary patching, Go plugins, dynamic shared libraries, marketplaces and automatic installation from AI-generated UI are excluded. External Go code linked into the host is trusted code, not sandboxed by the widget contract.

Keep the package manager out of the root runtime import graph. Start with `cmd/goyui` and `internal/pkgmgr` in the same repository; split into a separate module only if dependency or release management justifies it. The CLI may invoke the approved Go compiler using `os/exec.CommandContext`; deployed GUI applications may not. Do not invoke a shell or interpolate command strings.

### 30.1 Developer workflow

```sh
goyui init --entrypoint ./cmd/dvsplit-gui
goyui add https://github.com/archeopternix/goyui-imageviewer
goyui add github.com/archeopternix/goyui-imageviewer@v1.2.0
goyui list
goyui update media.imageviewer --version v1.3.0
goyui remove media.imageviewer
goyui sync
goyui build
```

`add`, `update` and `remove` operate on bundles (Go modules), not individual widget binaries. A widget ID may resolve to its owning bundle; if removal affects multiple widgets, show all affected IDs and require explicit approval. `add` and `update` resolve a candidate, display its exact version and source, then apply only after approval. Default behavior is to rebuild and validate generated artifacts as part of the transaction. `--dry-run` prints a plan without modifying the project, though resolution may populate a tool-owned download cache. `--yes` is only for previously approved sources and exact versions in CI; never silently approve arbitrary new code. `sync --locked` restores/checks the locked graph without upgrading it. `build` verifies generated registration and builds the configured entrypoint. A separate `doctor` command reports toolchain, project and compatibility problems.

## 31. Package discovery and manifest contract

Accept HTTPS GitHub repository roots and canonical GitHub Go module paths, optionally suffixed with an explicit version, tag or commit query. Reject URLs containing credentials, query strings, fragments, arbitrary hosts, shell characters or ambiguous `/tree/` and `/blob/` paths. Normalize URLs to module candidates, including explicit `/v2` and later major module suffixes; do not strip major suffixes from canonical module paths. Initially support public modules whose declared module path matches the resolved candidate. Document private-module support as later work using the developer's explicitly configured Go credentials and GOPRIVATE policy; never collect or persist tokens. Custom domains, submodules with ambiguous URLs and monorepo discovery require an explicit module path and are not auto-discovered in the first version.

Resolve an unversioned candidate via the Go module resolver, then pin the returned canonical module version (including a pseudo-version for an explicitly selected commit). Present the exact version before approval. Do not store `latest`, branches or floating tags as lock entries. Fetch the immutable module content using `go mod download -json module@version`; inspect the returned module path, version, directory, Sum and GoModSum. Read the manifest from that downloaded module root, not from an unrelated GitHub default branch. Reject mismatches with the declared module path and requested canonical version. A missing manifest is a clear incompatibility error, not authorization to scan and execute arbitrary packages.

### 31.1 Manifest example (`goyui.yaml` at the module root)

```yaml
manifestVersion: 1
package:
  name: goyui-imageviewer
  module: github.com/archeopternix/goyui-imageviewer
  version: v1.2.0
  license: MIT
  description: Image viewer with zoom and pan
compatibility:
  goyui: ">=1.0.0 <2.0.0"
  contractMajor: 1
  go: ">=1.27"
  cgo: false
  platforms: [windows/amd64, linux/amd64, darwin/arm64]
registration:
  package: github.com/archeopternix/goyui-imageviewer
  function: Register
widgets:
  - id: media.imageviewer
    name: Image Viewer
  - id: media.thumbnail
    name: Thumbnail
```

The optional documentation block is:

```yaml
documentation:
  readme: README.md
  examples: examples/
```

The manifest is installation metadata, not a second source of truth for widget properties. The frozen registry's WidgetSpec remains authoritative. Verify that actual registered IDs match the manifest exactly, and reject duplicate IDs or undeclared registrations. Permit an omitted package version when the manifest is reused across tagged releases; if present, require equality to the resolved version. The version range parser must support only a documented subset of comparator expressions (`>=`, `>`, `<=`, `<`, `=`, space-separated conjunctions) and compare Go module versions semantically, not lexically. Prefer `golang.org/x/mod/semver` where appropriate; verify dependency compatibility. Do not claim compatibility solely because the package declares it. Check the actual toolchain, registry contract, target build and platform constraints. The `go` range is a toolchain requirement, not a promise that an unreleased toolchain exists.

Use a strict manifest schema and bounded parsing: reject unknown fields, duplicates, aliases, custom tags, multiple documents, invalid IDs, excessive nesting and oversized input. Require registration import paths to belong to the resolved module and use a fixed exported signature, `Register(*goyui.WidgetRegistry) error`. Treat manifest strings as data; never execute commands or templates supplied by a widget. Documentation paths must be relative to the downloaded module root and must not escape via traversal or symlinks.

## 32. Project configuration and reproducibility

Example `goyui.project.yaml`:

```yaml
version: 1
application:
  name: dvsplit
  entrypoint: ./cmd/dvsplit-gui
framework:
  module: github.com/archeopternix/goyui
  version: v1.3.0
extensions:
  - module: github.com/archeopternix/goyui-imageviewer
    version: v1.2.0
    approved: true
build:
  cgo: false
  goos: windows
  goarch: amd64
  output: bin/dvsplit-gui.exe
generate:
  registry: true
  schema: true
  documentation: true
  catalog: true
```

Framework version here is illustrative, not an available release. Project configuration declares approved direct widget bundles; `go.mod` and `go.sum` remain authoritative for the actual Go module graph. Go's minimal version selection may raise a requested version due to transitive constraints. Inspect the final selected graph with `go list -m -json all`; reject an unapproved version change and display the affected modules before committing. Do not silently downgrade unrelated dependencies or remove dependencies required by application source. Existing replace directives and workspaces must be detected; reject unsupported local replacements in the reproducible mode rather than ignoring them.

Generate `goyui.lock.json` with format version, canonical module paths and versions, module and go.mod checksums, manifest SHA-256, approved source, registered IDs, framework/contract version and relevant resolved module graph. Store toolchain version and target in the lock or a separate build record; never store local cache paths, credentials or timestamps in deterministic generated artifacts. Commit configuration, lock, go.mod, go.sum and generated source. Lock validation verifies both the selected module graph and the expected catalog; it is not a replacement for Go's integrity mechanisms. Reproducible dependency selection does not imply bit-identical binaries across environments. Use `-trimpath`, a pinned toolchain and a documented build environment where appropriate.

## 33. Transactional installation, registration and build

### 33.1 Pipeline

1. Locate and validate project root, module and entrypoint. Acquire a project-local operation lock; refuse concurrent mutations. Capture hashes of files to be changed and identify uncommitted changes that could be overwritten.
2. Resolve and download the exact candidate using the approved Go toolchain. Parse its manifest without executing package code. Check compatibility, source, license policy and checksum metadata.
3. Display plan: module/version, widget IDs, dependency changes, license, target, required permissions and warning about native code. Obtain explicit source/version approval before any package execution. An unavailable or incompatible module leaves the project unchanged.
4. Prepare a staging copy of the project (including required local source/resources) or equivalent isolated transaction directory. Preserve relative module layout. Reject unsupported workspace/replace arrangements. Modify staged project manifest and Go module requirements, generate imports before tidying, run `go mod tidy` when appropriate, and inspect dependency changes. Never edit module cache files.
5. Generate deterministic registration source in an importable package (e.g. `internal/uiwidgets`) shared by the GUI entrypoint and a developer-only metadata command. Generate with `go/ast` or safe templates plus `go/format`; validate all identifiers/import paths; no raw manifest-controlled code fragments. Ensure the application has an explicit integration hook; never silently patch arbitrary user source.
6. Compile the registration helper and host for the configured target with CGO disabled. Audit selected dependencies and build tags. Execute metadata extraction only after approval, in the controlled environment defined in section 34. Compare actual registry contents with manifests. The helper is built for the developer host; if an extension cannot run on that host, require target-native extraction or a separately verified static catalog instead of pretending cross-target execution works.
7. Generate schema, catalog and Markdown from the same frozen registry. Perform validation and generator check. Compile the final application to a staged output path. Never launch the newly built application automatically.
8. Recheck original hashes, then commit managed files using staged replacements, backups and a transaction journal. Multi-file changes are not inherently atomic; recover on interruption. Publish executable only after successful validation and commit. On failure restore managed files and retain diagnostic output; external caches may remain. Do not overwrite changes made concurrently by the user.

### 33.2 Generated registry

```go
// Code generated by GoYUI. DO NOT EDIT.
package uiwidgets

import (
    yui "github.com/archeopternix/goyui"
    imageviewer "github.com/archeopternix/goyui-imageviewer"
)

func RegisterAll(r *yui.WidgetRegistry) error {
    if err := yui.RegisterBuiltins(r); err != nil {
        return err
    }
    return imageviewer.Register(r)
}
```

The actual generator must assemble all registrations in a fresh registry or use the transactional batch contract from section 25, so failure never publishes a partially populated registry. The host calls RegisterAll exactly once during its explicit startup configuration and freezes the successful registry. A developer-only metadata helper calls the same registration code. `goyui init` generates a starter project or reports the required integration hook for an existing project. It must not pretend every arbitrary Go application is already integrated.

Fluent code still imports the typed external builder normally. Installing a module does not automatically rewrite application layouts or make arbitrary methods available in the root GoYUI package. YAML/JSON can reference the widget's registered ID if it has a wire factory and is authorized by host policy. Native-only widgets are documented and included in catalog but excluded from wire schema. If removing a module breaks Fluent imports or wire documents, report the references and fail the transaction unless the developer resolves them; never delete handwritten source.

### 33.3 Generated artifacts

```text
internal/uiwidgets/widgets_gen.go
schema/app.schema.json
schema/widgets.catalog.json
docs/widgets/index.md
docs/widgets/media.imageviewer.md
```

Keep a managed-file manifest so removal deletes only stale generated files owned by GoYUI. Never delete or overwrite handwritten tutorials. Use the existing standardized documentation template (section 26). An extension-aware catalog, schema, IDE completion and AI discovery are regenerated after any successful install/update/remove. Standard CLI can use the generated static catalog for structural checks; actual host reference resolution requires the authorized host manifest/registry.

## 34. Supply-chain security and execution policy

- External Go modules can contain arbitrary code, including `init` functions. Prohibiting implicit registration does not prevent a third-party initializer from executing when a linked helper or application runs. Build success, hashes, signatures and manifest declarations do not establish trust.
- Fetch and inspect metadata before executing any extension code. Use explicit approval for each source and selected version; changed versions or newly introduced transitive dependencies require review under project policy. Verify module sums via the configured Go checksum infrastructure where applicable; private or excluded modules have different trust guarantees. Never automatically set GOSUMDB=off or relax GOPRIVATE/GONOSUMDB.
- Invoke only allowlisted Go commands with explicit argument arrays, controlled working directory, cancellation, bounded subprocess output and timeouts. Avoid inherited untrusted GOFLAGS or compiler/tool overrides. Pin GOTOOLCHAIN to the approved installed toolchain (`local` when appropriate) to prevent surprise automatic toolchain downloads. Use `CGO_ENABLED=0`; inspect real target dependency graph and build inputs rather than trusting `cgo: false` in a manifest.
- Never invoke third-party `go generate`, install scripts, shell commands or arbitrary downloaded binaries. `go build` does not automatically execute `go generate`; do not treat that as a complete sandbox.
- Build in a least-privilege environment; run registry metadata extraction only in a genuinely isolated, restricted environment when dealing with untrusted code. No user secrets, host home directory, privileged credentials, writable source tree or unrestricted network access. Go subprocess configuration alone is not OS sandboxing. If isolation is unavailable, refuse execution for untrusted packages and require a reviewed trusted source or an explicitly approved static metadata-only path. Static metadata is unverified until compared with actual registration. Do not claim to implement a cross-platform sandbox in the MVP.
- License detection is advisory unless verified against actual files and dependencies. Enforce an explicit license policy with unknown-license handling; optional vulnerability scanning may use a separately installed developer tool (e.g. govulncheck) only when configured. No mandatory external runtime scanner. Audit licenses of distributed dependencies.
- The final executable inherits the host process permissions. Wire-level capability restrictions protect document interpretation, not malicious native widgets. Never allow a YAML document, JSON payload or AI agent to install or enable packages automatically.

## 35. Implementation modules and APIs

```text
cmd/goyui/                 # existing CLI plus package management commands
internal/pkgmgr/
  manifest.go              # strict typed bundle manifest
  project.go               # project discovery and validation
  resolve.go               # normalize and resolve immutable Go modules
  toolchain.go             # controlled Go subprocess execution
  plan.go                  # candidate changes and approval summary
  generate.go              # typed import/registration generation
  lock.go                  # lock and checksum verification
  transaction.go           # staged writes, journal and recovery
  build.go                 # target build and artifact publication
  policy.go                # trust, license and compatibility policy
```

Use concrete types by default; a small subprocess runner interface is appropriate at the process boundary. Suggested API (not yet implemented):

```go
func (m *Manager) PlanAdd(ctx context.Context, source string) (Plan, error)
func (m *Manager) Apply(ctx context.Context, plan Plan, approval Approval) error
func (m *Manager) PlanUpdate(ctx context.Context, id, version string) (Plan, error)
func (m *Manager) PlanRemove(ctx context.Context, id string) (Plan, error)
func (m *Manager) Build(ctx context.Context) error
```

Approval must bind to the resolved plan hash and exact module versions. Apply rechecks the plan and project state; a stale plan is rejected. Return wrapped errors with phase, module/version and safe diagnostic context. Redact secrets and sensitive local paths from exported logs. Reuse existing schema/docs/registry generators rather than adding parallel implementations.

## 36. Package manager delivery, effort and acceptance gates

Deliver after the native extension contract and aggregate catalog/schema tooling are stable. Suggested order: manifest and URL resolution; project/lock management; generated imports and startup hook; staged build and metadata export; update/remove and recovery; documented external-package example. Demonstrate using a real external image viewer or small reference composite widget and a separate host without changing the core. Maintain Windows-first runtime verification; developer CLI portability must be verified independently.

| Work package | Additional Go lines (estimate) | Person-days (estimate) |
|---|---:|---:|
| Manifest and resolution | 250–400 | 1.5–3 |
| Go module integration and dependency management | 350–550 | 2–4 |
| Registry generation and CLI integration | 250–450 | 1.5–3 |
| Build and transaction management | 150–250 | 1–2 |
| Compatibility and security policy | 200–350 | 2–3 |
| **Total** | **1,200–2,000** | **8–15** |

These are planning estimates, excluding a general-purpose OS sandbox, private-repository support, public marketplace, graphical manager, exhaustive automated security tests and dynamic AI runtime. Robust recovery and cross-platform isolation can increase effort. Full scope through package management is approximately 37–63.5 person-days (29–48.5 plus 8–15), before separately identified metadata overhead or backend/platform gaps. The original dvsplit code reduction target remains unchanged; tooling is developer-only and does not increase application-specific GUI code except for the explicit registration hook.

Acceptance scenarios (manual/compile-first unless automated tests are separately authorized):

- A GitHub root URL resolves a compatible public module, pins its exact version, verifies its manifest and presents a plan before code execution.
- A bundle with multiple widgets is registered and appears in standardized Markdown, catalog and extension-aware schema; native-only widgets stay out of wire schema.
- The host builds with `CGO_ENABLED=0`; final binary runs without Go tooling, widget source files or external runtime libraries beyond documented OS requirements.
- A typed external builder compiles and a wire-capable widget resolves by ID through the same implementation; no change to GoYUI core.
- Duplicate IDs, incompatible versions, malformed manifests, traversal, missing registration functions and failed target builds are rejected without publishing partial managed files.
- Unapproved sources or versions and unexpected selected module upgrades are refused; locked sync does not upgrade dependencies.
- Update and remove refresh all generated artifacts; removal fails safely if handwritten Go code or configured wire documents still require the bundle.
- Forced interruption and build failure preserve prior usable source/configuration/output through recovery; concurrent edits are not overwritten.
- Registry metadata helper is not executed before trust approval, and no third-party generator or install script is invoked. Unavailable required isolation is reported as a blocker.
- Repeated generation from the same locked graph is deterministic, and `go build`, `go vet`, formatting and CGO-disabled dependency audit succeed on the approved toolchain.

Reference documentation for implementation: https://go.dev/ref/mod ; https://pkg.go.dev/cmd/go ; https://pkg.go.dev/os/exec ; https://pkg.go.dev/golang.org/x/mod/semver . Verify exact tool behavior against the pinned installed Go version. No package manager, widget or repository modification has been implemented by this specification revision.


## 37. Widget inventory and implementation action matrix (v1.5)

Inventory baseline: preceding GoGPU/UI discussion, dated 2026-12-03. Upstream reference: https://github.com/gogpu/ui . This is a planning inventory, not a verified API audit or a claim that GoYUI is implemented. Resolve and pin a concrete upstream revision before implementation. The event names below are proposed GoYUI contracts, not assertions about exact upstream callbacks. Where an event is unsupported, either adapt using public APIs, document the gap, or defer it; never silently fake support.

P1 = initial reference application or foundational scope; P2 = subsequent general/business coverage; P3 = optional specialist scope. `none` means no required public user-action event; lifecycle and reactive binding still apply. Event payload types are illustrative and must be specified in WidgetSpec. Roadmap entries are tracked separately and may overlap with proposed GoYUI composites.

### GoGPU interactive widget packages (27)

Reuse / adapt; upstream availability reported in the preceding inventory, not independently re-audited in this revision. P1 denotes essential native or reference-app coverage; P2 broader coverage; P3 specialist coverage.

| Widget | Priority | Proposed events/actions | Required implementation action |
|---|---|---|---|
| Button | P1 | click | Map variants, disabled state and keyboard activation |
| Checkbox | P1 | change(bool) | Map checked and optional indeterminate state |
| Radio | P2 | change(option) | Enforce group selection and stable option IDs |
| TextField | P1 | change(string), submit | Map text binding, validation, focus and clipboard |
| Dropdown | P1 | change(option) | Map options, selection and empty state |
| Slider | P2 | change(number) | Map min/max/step and typed numeric binding |
| ListView | P2 | select(id), activate(id) | Adapt virtual data source and stable IDs |
| GridView | P2 | select(id), activate(id) | Adapt virtual grid and item renderer |
| TreeView | P2 | select(id), expand(id) | Map hierarchy and expansion state |
| DataTable | P2 | select(id), sort(column) | Map columns, data source and sorting |
| LineChart | P2 | select(point) if supported | Map series, axes and bounded live updates |
| ScrollView | P1 | scroll(offset) if supported | Map viewport and scrolling behavior |
| TabView | P2 | change(tab) | Map child panels and active tab |
| SplitView | P2 | resize(ratio) | Map orientation and pane constraints |
| Collapsible | P2 | change(bool) | Map expanded state and child visibility |
| Docking | P3 | layoutChange if supported | Verify docking lifecycle and persist layout |
| Toolbar | P2 | action(id) | Compose commands and keyboard shortcuts |
| Menu | P2 | action(id) | Map menu tree, shortcuts and context menu |
| Stripe | P3 | select(id) | Map side navigation and focus |
| TitleBar | P3 | windowAction if supported | Verify platform-specific window controls |
| ProgressBar | P1 | none | Bind normalized progress and indeterminate state if supported |
| Progress | P1 | none | Map spinner and circular progress variants |
| Dialog | P1 | result, close | Map modal ownership, confirm and cancellation |
| Popover | P2 | open, close | Map anchoring, focus and dismissal |
| Badge | P2 | none | Map label, count and semantic styling |
| Chip | P2 | select, remove if supported | Map filter/action variants |
| GPUView | P3 | resize, render lifecycle | Expose restricted native rendering hook; verify GPU ownership |

### GoGPU primitives and layouts (10)

Reuse existing layout/rendering mechanisms; do not build a parallel layout engine.

| Widget | Priority | Proposed events/actions | Required implementation action |
|---|---|---|---|
| Box | P1 | none | Map padding, border, background and child constraints |
| HBox | P1 | none | Expose Row alias and horizontal alignment |
| VBox | P1 | none | Expose Column alias and vertical alignment |
| Text | P1 | none | Expose Label alias and typography |
| Image | P1 | none | Map image source, fit and resource disposal |
| Expanded | P1 | none | Map grow/flex behavior without duplicate layout rules |
| RepaintBoundary | P3 | none | Verify caching and invalidation before exposing |
| Flexbox | P2 | none | Map native flex properties and wrapping |
| Grid | P1 | none | Map tracks, spans and spacing |
| Stack | P2 | none | Map overlay order and hit testing |

### General application components (15)

Compose existing widgets wherever possible; native platform bridges only where required.

| Widget | Priority | Proposed events/actions | Required implementation action |
|---|---|---|---|
| FilePicker | P1 | change(path), cancel, drop | Implement file filters, path validation and native dialog feasibility |
| DirectoryPicker | P1 | change(path), cancel | Implement directory selection and platform fallback |
| FileDropZone | P1 | drop(paths) | Map DnD, accepted files and rejection feedback |
| LogPreview | P1 | open | Implement bounded tail preview and viewer launch |
| LogViewer | P1 | copy, close, scroll | Implement bounded paging, live tail and clipboard |
| JobActions | P1 | start, simulate, cancel | Connect buttons to shared job state machine |
| JobProgress | P1 | none | Bind job progress, spinner and terminal state |
| StatusBar | P1 | none | Compose status text and optional counters |
| Notification | P2 | dismiss, action(id) | Implement severity, lifetime and action handling |
| Toast | P2 | dismiss | Implement overlay queue and accessible announcements |
| SearchBox | P2 | change(query), submit | Implement debounce and cancel stale searches |
| SettingsPanel | P2 | apply, reset | Compose validated settings and host-owned persistence |
| Wizard | P2 | next, back, finish, cancel | Implement step navigation and validation gates |
| TextArea | P2 | change(string), submit if configured | Verify multiline support; implement editor only if missing |
| MarkdownViewer | P3 | linkAction | Render safe subset; external links require host policy |

### Business widgets (20)

Use typed domain values, never embed business logic in generic widgets.

| Widget | Priority | Proposed events/actions | Required implementation action |
|---|---|---|---|
| Form | P1 | submit, reset | Aggregate fields, validation and typed values |
| FormField | P1 | change(value) | Compose label, input, required marker and error |
| ValidationSummary | P1 | select(fieldID) | Collect diagnostics and focus invalid fields |
| IntegerField | P2 | change(int) | Parse and validate signed integer and bounds |
| DecimalField | P2 | change(decimal) | Use exact decimal domain type and locale formatting |
| CurrencyField | P2 | change(money) | Bind amount and currency separately or typed money |
| PercentageField | P2 | change(decimal) | Define ratio versus percent semantics explicitly |
| PasswordField | P2 | change(secret) | Mask display and exclude secret values from logs/catalogs |
| EmailField | P2 | change(string) | Validate syntax without claiming address existence |
| DateField | P2 | change(date) | Define date-only semantics and calendar selection |
| DateRangeField | P2 | change(range) | Validate ordering and optional open bounds |
| MultiSelect | P2 | change(ids) | Manage stable selected IDs and keyboard navigation |
| AutoComplete | P2 | query, select(id) | Cancel stale lookups and map typed results |
| LookupField | P2 | select(id), clear | Use host-provided lookup service and display labels |
| EditableDataTable | P2 | edit, commit, cancel | Implement typed cell editing and validation |
| FilterBar | P2 | change(filter), reset | Compose typed filter criteria without query injection |
| MasterDetail | P2 | select(id) | Compose master list and detail lifecycle |
| Pagination | P2 | change(page) | Support bounded page or cursor model |
| AddressForm | P3 | change(address), submit | Compose locale-aware fields without mandatory external services |
| KanbanBoard | P3 | move(cardID, columnID) | Compose columns and host-approved drag/drop transitions |

### Media widgets (11)

Separate rendering from media decoding; do not require external executable or CGO in runtime.

| Widget | Priority | Proposed events/actions | Required implementation action |
|---|---|---|---|
| ImageViewer | P1 | zoom, pan, loadError | Implement fit, zoom, pan, bounded decode and cache |
| Thumbnail | P2 | activate | Implement scaled image with bounded cache |
| ImageGallery | P2 | select(id), activate(id) | Compose virtual grid and thumbnails |
| ImageComparison | P2 | change(split) | Compose synchronized images and comparison slider |
| Histogram | P2 | none | Compute bounded image histogram and render chart |
| Timeline | P3 | seek, select(range) | Define exact time units and viewport mapping |
| VideoPlayer | P3 | play, pause, seek, ended, error | Gate on pure-Go decoder/audio/output feasibility |
| AudioPlayer | P3 | play, pause, seek, ended, error | Gate on pure-Go audio decoding and device output |
| AudioWaveform | P3 | seek, select(range) | Compute downsampled waveform without full-file buffering |
| CropEditor | P3 | change(rect), apply, cancel | Map display coordinates to source pixels |
| ColorAdjustment | P3 | change(settings), apply, reset | Preview non-destructive adjustments and typed parameters |

### Dashboard widgets (11)

Prefer reusable native chart capabilities; use custom drawing only for missing chart types.

| Widget | Priority | Proposed events/actions | Required implementation action |
|---|---|---|---|
| KPICard | P2 | activate if interactive | Compose value, unit, delta and accessible label |
| BarChart | P2 | select(datum) | Implement categorical axes and selection |
| PieChart | P2 | select(datum) | Validate nonnegative values and zero total |
| DonutChart | P2 | select(datum) | Reuse pie rendering with inner radius |
| AreaChart | P2 | select(point) | Reuse line-series model with filled region |
| ScatterChart | P3 | select(point) | Implement numeric axes and hit testing |
| Gauge | P3 | none | Map bounded value and thresholds |
| Heatmap | P3 | select(cell) | Implement color scale and accessible cell labels |
| Sparkline | P3 | none | Reuse compact line series without full axes |
| GanttChart | P3 | select(task), change(range) if editable | Map time intervals and dependency display |
| Calendar | P3 | select(date), navigate | Define date/timezone and locale semantics |

### Upstream roadmap candidates (18; not counted as available)

Previously reported roadmap candidates; verify actual release status before adopting. Prefer upstream implementation or explicitly defer; avoid duplicate widgets.

| Widget | Priority | Proposed events/actions | Required implementation action |
|---|---|---|---|
| RichText | P3 | linkAction | Verify rich text support and safe formatting |
| NumberField | P2 | change(number) | Reuse for numeric field adapters if adequate |
| ToggleSwitch | P2 | change(bool) | Adapt boolean state |
| SegmentedControl | P2 | change(option) | Adapt grouped selection |
| SearchField | P2 | query, select | Evaluate as SearchBox base |
| DatePicker | P2 | change(date) | Evaluate as DateField base |
| TimePicker | P3 | change(time) | Define local time semantics |
| ColorPicker | P3 | change(color) | Define color space and alpha |
| Accordion | P2 | change(section) | Reuse collapsible components if absent |
| Breadcrumb | P2 | navigate(id) | Map navigation path |
| Stepper | P2 | change(step) | Evaluate as Wizard base |
| Sheet | P3 | open, close | Map overlay and focus |
| NavigationRail | P3 | select(id) | Evaluate as Stripe alternative |
| CodeEditor | P3 | change(text) | Defer unless upstream stable |
| Terminal | P3 | input | Defer; requires explicit process security policy |
| Canvas | P3 | pointer, resize | Evaluate native custom drawing API |
| Carousel | P3 | change(index) | Map viewport and navigation |
| VirtualTable | P3 | select, sort | Evaluate as scalable DataTable base |

## 38. Shared infrastructure and design systems

| Upstream package / capability | Required action |
|---|---|
| dnd | Adapt file and item drop; validate inputs and target lifecycle |
| state | Reuse signals where safe; marshal UI updates onto UI thread |
| registry | Verify public factory API; bridge explicit application-owned registry |
| plugin | Evaluate compatibility; no runtime native plugin loading |
| animation / transition | Reuse timing and respect reduced motion |
| focus / event / gesture | Map keyboard, focus, pointer and gesture semantics |
| a11y | Preserve accessible roles, names, focus and state announcements |
| i18n | Map locale and translation; host supplies translations |
| icon | Reuse icons; document licensing and fallback |
| theme | Map Material Design 3, Fluent, Cupertino and DevTools; verify availability |
| offscreen | Evaluate headless rendering for developer verification |
| cdk | Reuse custom widget helpers where API permits |

## 39. Mandatory actions for every widget

1. Verify upstream package, pinned version, public API, platform behavior, license and CGO-disabled dependency graph. Classify as direct adapter, composite, custom implementation or deferred.
2. Define stable namespaced ID, typed properties, defaults, constraints, binding direction, event payloads, capabilities, lifecycle, accessibility and examples in the shared WidgetSpec contract. Mark native-only capabilities explicitly.
3. Implement a typed Fluent builder and native factory using the same implementation. Register explicitly with an application-owned registry. Do not duplicate upstream layout or rendering logic.
4. Map events to typed callbacks; document firing conditions, ordering, UI-thread affinity, cancellation and error behavior. Runtime wire actions resolve only through the approved registry. Passive widgets need no artificial action callback.
5. For wire-capable widgets, generate or supply schema, strict decoder, semantic validation and YAML-to-Go mapping. Document unsupported native callbacks and data sources; reject rather than silently dropping them.
6. Generate standardized Markdown and machine-readable catalog, with working Fluent examples and YAML/JSON examples when supported. Include package/version, implementation status, platform limitations and required permissions. External packages follow exactly the same process.
7. Verify compilation, formatting, dependency graph, keyboard navigation, focus, resize, binding updates and disposal. Exercise relevant event and error scenarios manually under the existing compile-first policy; add automated tests only when separately authorized.
8. Record verified/deferred status, actual upstream symbol and revision, remaining gaps, ownership and acceptance evidence. A proposed widget must not be advertised as available until its gate passes.

## 40. Package ownership and delivery order

| Package / planned module | Inventory count | Scope |
|---|---:|---|
| goyui | 37 | 27 interactive packages and 10 primitive/layout entries |
| goyui-components | 15 | General application components |
| goyui-business | 20 | Typed forms and business controls |
| goyui-media | 11 | Image, audio and video tools |
| goyui-charts | 11 | Dashboard controls and charts |
| **Total** | **94** | Planning entries, including aliases/layouts, not 94 independent native widget implementations |

The 18 roadmap candidates are additional tracking entries, not included in 94. Some may replace planned composites or adapters after upstream verification. Maintain these as logical package boundaries first; split repositories only when useful, using the existing package manager and manifest contract. The 37/57 split is a planning classification, not a guarantee of upstream feature parity.

Delivery sequence: (1) pin upstream and implement the P1 foundation; (2) deliver file/directory selection, drop, log preview/viewer, job actions/progress and status bar for dvsplit, plus nonvisual close guard and job lifecycle; (3) validate dvsplit feature parity and code reduction; (4) add remaining general components and P1 image viewer/forms according to reference-app needs; (5) deliver broader P2/P3 business, media and dashboard scope on demand. Do not block the Fluent MVP on wrapping all 37 entries. Do not force video/audio players, terminal or advanced charts into the initial release.

## 41. Inventory acceptance and planning limits

- Generate a deterministic catalog from registered specs, not a manually maintained list of purportedly available widgets. Include implementation status, events, supported frontends and required capabilities.
- Demonstrate a native built-in adapter, a composite application component and an external custom widget through the same metadata/documentation pipeline.
- Installing/removing a bundle updates only the relevant registry, schema, documentation and catalog entries; unsupported wire widgets are excluded from wire schema.
- Every P1 dvsplit requirement must have an identified owner and validated behavior, including simulation, cancellation, close guard, five-line log preview, bounded log viewer and file selection.
- Maintain a separate upstream verification backlog for roadmap items. No unavailable upstream functionality may be represented as shipped.
- Previous estimate of 37–63.5 person-days covers the framework/tooling scope in section 36, not implementation of the complete 94-entry portfolio. Estimate remaining widgets individually after the pinned backend audit, especially native dialogs, rich editing, media playback and custom charts. No new total is asserted without that audit.
- No source repository changes or runtime implementation are performed by this document revision.
