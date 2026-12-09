# goyui
GoYUI is a native Go desktop UI project inspired by Thinlet. It uses method chaining and ordinary Go functions for composition. GoGPU/UI supplies widgets, layout, rendering and input.

## Fluent Go quickstart

```go
package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
)

func main() {
	name := yui.NewValue("")
	err := yui.Window("Example").Size(640, 400).Padding(16).Gap(12).Children(
		yui.TextField("Name").Bind(name),
		yui.Button("Clear").OnClick(func() { name.Set("") }),
	).Run()
	if err != nil {
		log.Fatal(err)
	}
}
```

Use `Row`, `Column`, and `Grid` to compose controls. Create and update widgets on the UI thread. Workers can call `App.Post` to queue bounded UI work and wake an idle window. A successful post means the callback was queued. Cancelling its context or shutting down the app can discard a pending callback. On Windows, close veto requires the pinned [GoGPU close-veto patch](docs/backend-capabilities.md).

Use `TextArea("Notes", notes)` for an editable multiline string binding or `ReadOnlyTextArea("Notes", notes.AsReadonly())` for a selectable, copyable preview.

[GoYUI Studio](examples/showcase/README.md) demonstrates native controls, data views, file and job workflows, and GPU rendering through the public GoYUI API. The [backend feasibility report](docs/backend-capabilities.md) records the verified GoGPU capabilities on Windows.

Build Studio on Windows from the repository root with Go and Git installed.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File ./scripts/build-showcase.ps1
.\dist\goyui-studio.exe
```

The script builds for the host with CGO disabled and applies the pinned close-veto patch on Windows. Set `-OutputPath` to choose another artifact path. Relative output paths are resolved from the caller's directory.

## Window appearance

The default window profile is Fluent. Opt in to Windows system appearance and compact spacing with:

```go
yui.Window("Example").Appearance(yui.AppearanceOptions{
	Profile: yui.System,
	Density: yui.Compact,
}).Children(yui.Button("Save").Primary())
```

`System` resolves to the Windows 11 profile on Windows and Fluent on other platforms. `Windows11` selects the Windows profile explicitly. Set `Mode` to `LightMode`, `DarkMode`, or `SystemMode`, and set `Accent` to an RGB hex value or enable `SystemAccent`. On Windows, system preferences refresh on supported registry changes and when the window regains focus. An explicit `Window.Theme` overrides the appearance profile. `App.UseAppearance` changes the mounted window on the UI thread, preserving widget instances and bindings. Standard, compact, and comfortable density affect Windows 11 buttons, fields, dropdown triggers, and panels.

Existing `Theme`, `WithTheme`, and `UseTheme` calls continue to support Fluent, Material, Cupertino, and DevTools. Window chrome and native pickers come from the OS. GoGPU paints the controls. The [backend report](docs/backend-capabilities.md) lists profile coverage and fallbacks.

## File-job example

On Windows, run the example from the repository root with the close-veto patch:

```powershell
go run ./internal/cmd/gogpu-patch run ./examples/filejob
```

Choose a text or Markdown file and an output directory. You can also drop the input on the window. Simulate validates the inputs and logs the plan. Start runs a mock job. Try Cancel, inject a failure at item 20, or request a window close during a run. Close again after cancellation completes. The log shows the five latest entries and supports paging, live tail, copying the displayed page, and whole-log copy up to 4 MiB. The example creates a temporary log and removes it on exit.

Applications can build this workflow with `FilePicker`, `DirectoryPicker`, `NewJob`, `JobActions`, `JobProgress`, and `LogViewer`. Native picker calls are enabled on Windows and macOS. The example uses simulated work and leaves the chosen output directory untouched.

## Widget extensions

The [extensions example](examples/extensions) registers a composite and a native GoGPU-backed widget from a separate package. Export the application's catalog or render a widget's Markdown reference from the same registered descriptors.

`NativeWithAppearance` supplies an `AppearanceContext` to a custom GoGPU widget. Call `Snapshot` during layout and painting to read the current semantic colors and metrics.

```powershell
go run ./examples/extensions -catalog
go run ./examples/extensions -describe example.counter-panel
```

## Business and media widgets

Import `github.com/archeopternix/goyui/business` for business widgets and `github.com/archeopternix/goyui/media` for media widgets. `yui.RegisterBuiltins` includes both groups in the catalog. Use `business.Register` or `media.Register` when registering a group separately.

Use `yui.IntegerField` in place of `business.IntegerField`. The catalog ID stays `integerfield`. Lookup and playback take the app as the first argument, for example `business.LookupField(app, ctx, ...)` and `media.VideoPlayer(app, ctx, ...)`.

`DecimalField` and `CurrencyField` use exact decimal values with a dot or comma separator. `PercentageField` uses percentage points. Date fields use calendar dates without time zones. Keep password values out of application logs.

Use `DecodeImage`, `ImageHistogram`, `AdjustImage`, and `ReadWaveform` with explicit resource limits. `AudioPlayer` and `VideoPlayer` take a host-provided `MediaTransport` for decoding and output. GoYUI provides transport controls and video frame rendering.

The [core](doc.go), [business](business/doc.go), [media](media/doc.go), and [Studio example](examples/showcase/doc.go) document the implemented contracts beside the code.

## Widget list

Core widgets link to usage in the repository. Business and Media widgets link to the Go snippets shown in Studio’s Widget registry.

### Business

- [Address form](internal/widgetinventory/inventory.go#L29)
- [Auto-complete](internal/widgetinventory/inventory.go#L23)
- [Currency field](internal/widgetinventory/inventory.go#L16)
- [Date field](internal/widgetinventory/inventory.go#L20)
- [Date range field](internal/widgetinventory/inventory.go#L21)
- [Decimal field](internal/widgetinventory/inventory.go#L15)
- [Editable data table](internal/widgetinventory/inventory.go#L25)
- [Email field](internal/widgetinventory/inventory.go#L19)
- [Filter bar](internal/widgetinventory/inventory.go#L26)
- [Form](internal/widgetinventory/inventory.go#L12)
- [Form field](internal/widgetinventory/inventory.go#L13)
- [Kanban board](internal/widgetinventory/inventory.go#L30)
- [Lookup field](internal/widgetinventory/inventory.go#L24)
- [Master detail](internal/widgetinventory/inventory.go#L27)
- [Multi-select](internal/widgetinventory/inventory.go#L22)
- [Pagination](internal/widgetinventory/inventory.go#L28)
- [Password field](internal/widgetinventory/inventory.go#L18)
- [Percentage field](internal/widgetinventory/inventory.go#L17)
- [Validation summary](internal/widgetinventory/inventory.go#L14)

### Components

- [Code block](examples/showcase/catalog.go#L184)
- [Directory picker](examples/showcase/demo_files.go#L29)
- [File drop](examples/showcase/demo_files.go#L30)
- [File picker](examples/showcase/demo_files.go#L28)
- [Job actions](examples/filejob/main.go#L82)
- [Job progress](examples/filejob/main.go#L83)
- [Log viewer](examples/filejob/main.go#L86)
- [Markdown viewer](examples/showcase/demo_registry.go#L65)
- [Notification](examples/showcase/demo_feedback.go#L84)
- [Search box](examples/showcase/demo_files.go#L132)
- [Settings panel](examples/showcase/demo_settings.go#L75)
- [Status bar](examples/filejob/main.go#L74)
- [Toast](examples/showcase/demo_feedback.go#L50)
- [Wizard](examples/showcase/demo_settings.go#L63)

### Display

- [Badge](examples/showcase/demo_feedback.go#L111)
- [Chip](examples/showcase/demo_feedback.go#L113)
- [Data table](examples/showcase/demo_data.go#L220)
- [GPU view (TriangleView)](examples/showcase/demo_graphics.go#L59)
- [Grid view](examples/showcase/demo_data.go#L243)
- [Image](examples/showcase/catalog.go#L129)
- [Line chart](examples/showcase/demo_charts.go#L77)
- [List (ListView)](examples/showcase/demo_data.go#L242)
- [Progress bar](examples/showcase/demo_charts.go#L79)
- [Progress indicator (Indicator)](examples/showcase/demo_charts.go#L58)
- [Text](examples/showcase/catalog.go#L133)

### Inputs

- [Button](examples/showcase/studio.go#L319)
- [Checkbox](examples/showcase/demo_input.go#L80)
- [Dropdown](examples/showcase/demo_input.go#L84)
- [Integer field](media/edit.go#L114)
- [Radio](examples/showcase/demo_input.go#L82)
- [Slider](examples/showcase/demo_input.go#L61)
- [Text area](examples/showcase/demo_input.go#L78)
- [Text field](examples/showcase/demo_input.go#L53)

### Layout

- [Box](examples/showcase/demo_layout.go#L114)
- [Column (VBox)](examples/showcase/demo_layout.go#L101)
- [Expanded](examples/showcase/demo_layout.go#L116)
- [Flexbox (Flex)](examples/showcase/demo_layout.go#L123)
- [Grid](examples/showcase/demo_layout.go#L122)
- [Panel](examples/filejob/main.go#L80)
- [Repaint boundary](examples/showcase/demo_graphics.go#L73)
- [Row (HBox)](examples/showcase/demo_layout.go#L116)
- [Scroll view (Scroll and ScrollContent)](examples/showcase/demo_layout.go#L136)
- [Separator](examples/filejob/main.go#L85)
- [Stack](examples/showcase/demo_layout.go#L130)

### Media

- [Audio player](internal/widgetinventory/inventory.go#L44)
- [Audio waveform](internal/widgetinventory/inventory.go#L45)
- [Color adjustment](internal/widgetinventory/inventory.go#L47)
- [Crop editor](internal/widgetinventory/inventory.go#L46)
- [Histogram](internal/widgetinventory/inventory.go#L41)
- [Image comparison](internal/widgetinventory/inventory.go#L40)
- [Image gallery](internal/widgetinventory/inventory.go#L39)
- [Image viewer](internal/widgetinventory/inventory.go#L37)
- [Thumbnail](internal/widgetinventory/inventory.go#L38)
- [Timeline](internal/widgetinventory/inventory.go#L42)
- [Video player](internal/widgetinventory/inventory.go#L43)

### Navigation

- [Collapsible](examples/showcase/demo_navigation.go#L63)
- [Dialog](examples/showcase/demo_feedback.go#L93)
- [Docking (Dock)](examples/showcase/demo_navigation.go#L28)
- [Menu (MenuBar)](examples/showcase/demo_navigation.go#L42)
- [Popover](examples/showcase/demo_feedback.go#L109)
- [Split (SplitView)](examples/showcase/demo_navigation.go#L73)
- [Stripe](examples/showcase/demo_navigation.go#L46)
- [Tabs (TabView)](examples/showcase/demo_navigation.go#L48)
- [Toolbar](examples/showcase/demo_navigation.go#L72)
- [Tree (TreeView)](examples/showcase/demo_data.go#L244)

## Native verification

The base workflow was exercised on Windows amd64 with Go 1.27.3, patched GoGPU v0.54.1, GoGPU/UI v0.1.55, and Vulkan. File Job opened the native file and folder dialogs, accepted a native file-drop message, rejected an unsupported extension, simulated a run, recovered from an injected failure, cancelled through its Cancel button and native close guard, and removed its temporary log on exit.

The Windows checks also covered picker cancellation, Unicode editing and programmatic reset, exact clipboard text across CRLF and UTF-8 page boundaries, the 4 MiB whole-log copy limit, log truncation, subscription disposal on root replacement, and native extension mounting and unmounting. CGO-disabled builds passed for Windows amd64, Linux amd64, and macOS arm64. Linux and macOS GUI behavior, Explorer drag gestures, high-DPI interactions, and screen-reader announcements remain unverified.

The optional inventory was exercised on Windows with validated form submission, password masking, lookup, a Kanban drop, calendar navigation, typed table edits, image cropping, waveform rendering, and playback controls using a sample transport.
