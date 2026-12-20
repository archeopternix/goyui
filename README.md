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

GoYUI Studio demonstrates controls, data views, file and job workflows, and GPU rendering through the public API. [Studio guide](examples/showcase/README.md)

Pushing a version tag such as `v0.1.1` triggers the [release workflow](.github/workflows/release.yml). It publishes `goyui-studio` for Linux and macOS (amd64 and arm64) and Windows (amd64) with SHA-256 checksums on [GitHub Releases](https://github.com/archeopternix/goyui/releases).

The Windows release omits the close-veto patch. See the [Studio build instructions](examples/showcase/README.md#build-and-run) for a patched local build.

## Window appearance

See [Window appearance and accessibility](docs/codex-native-look-and-feel-modernization.md) for color and sizing examples, and [Multi-step forms and review lists](docs/goyui_delta_concept.md) for a form with fixed navigation and scrollable content.

The default window profile is Fluent. Opt in to Windows system appearance and compact spacing with:

```go
yui.Window("Example").Appearance(yui.AppearanceOptions{
	Profile: yui.System,
	Density: yui.Compact,
}).Children(yui.Button("Save").Primary())
```

`System` resolves to the Windows 11 profile on Windows and Fluent on other platforms. `Windows11` selects the Windows profile explicitly. Set `Mode` to `LightMode`, `DarkMode`, or `SystemMode`, and set `Accent` to an RGB hex value or enable `SystemAccent`. On Windows, system preferences refresh on supported registry changes and when the window regains focus. An explicit `Window.Theme` overrides the appearance profile. `App.UseAppearance` changes the mounted window on the UI thread, preserving widget instances and bindings. Standard, compact, and comfortable density affect Windows 11 buttons, fields, dropdown triggers, and panels.

`Theme`, `WithTheme`, and `UseTheme` select Fluent, Material, Cupertino, or DevTools. Window chrome and native pickers come from the OS. GoGPU paints the controls. [Profile coverage and fallbacks](docs/backend-capabilities.md)

Use `Window(...).MinSize(width, height)` to constrain resizing, including when a picker has already initialized the window. Set `AppearanceOptions.Styles` for light and dark semantic colors and shared field, text and progress metrics. Transparent colors and zero metrics inherit the profile.

The showcase’s **Dialogs and feedback** example demonstrates `Stepper`, `StatusChip`, `VirtualRows`, dashed boxes, `Text.MiddleEllipsis`, `TextField.TrailingHint` and styled icon buttons. Supply a label even for `ButtonStyle.IconOnly`. Use `FullColor` to preserve the original image colors. Otherwise the icon uses its alpha mask and the current foreground. `BoundStatusChip` observes both text and tone. Passing a nil action keeps chips out of the Tab order.

For a read-only list or scroll view inside a dialog, use `ShowDialogWithOptions` with `DialogOptions{Scrollable: true}`. Wheel and navigation keys scroll the content. Enter and Tab retain their existing dialog behavior.

## File-job example

On Windows, run the example from the repository root with the close-veto patch:

```powershell
go run ./internal/cmd/gogpu-patch run ./examples/filejob
```

Choose a text or Markdown file and an output directory. You can also drop the input on the window. Simulate validates the inputs and logs the work it would perform. Start runs a mock job. Try Cancel, inject a failure at item 20, or request a window close during a run. Close again after cancellation completes. The log shows the five latest entries and supports paging, live tail, copying the displayed page, and whole-log copy up to 4 MiB. The example creates a temporary log and removes it on exit.

Applications can build this workflow with `FilePicker`, `DirectoryPicker`, `NewJob`, `JobActions`, `JobProgress`, and `LogViewer`. Native picker calls are enabled on Windows and macOS. The example uses simulated work and leaves the chosen output directory untouched.

## Desktop interaction and image comparison

Run `go run ./examples/interaction` for a [standalone example](examples/interaction/main.go). Drag the divider or either image, zoom with the wheel, and hold Space to hide the second layer. Press F to fit the image.

- Register `Shortcut` values through `WithShortcuts`, `App.BindShortcuts` or `WindowBuilder.Shortcuts`. Later matches win. A held key fires once and releases on key-up or window blur. Text fields keep their shortcuts unless a binding sets `InTextFields`.
- Use `Button(...).Selected(signal)` for externally controlled selection or `.Toggle(value)` to flip a value before the click callback. Icon-only buttons retain their accessible label. Wrap a component in `Tooltip(child, label, TooltipOptions{...})` for delayed, positioned or observable help.
- Pass immutable image signals to `media.ImageViewport`. Publish replacement buffers on the UI thread. Share `ViewportState` for synchronized navigation. Zero zoom fits and zoom 1 maps one source pixel to one logical pixel. Picking and hovering report primary image coordinates, including its bounds origin. Comparison stretches the second image to the same extent. Divider changes reuse the two scaled buffers.
- Use `SliderWithOptions` for graded tracks and gesture callbacks. Shift reduces the step, Alt-click applies the configured reset value, and Escape restores the value at drag start. Wheel edits are opt-in. Use `OnChange` for live previews and `OnEnd` for commits. Cancellation restores the signal and calls `OnCancel`.

## Widget extensions

The [extensions example](examples/extensions) registers a composite and a native GoGPU-backed widget from a separate package. Export the application's catalog or render a widget's Markdown reference from the same registered descriptors.

`NativeWithAppearance` supplies an `AppearanceContext` to a custom GoGPU widget. Call `Snapshot` during layout and painting to read the current semantic colors and metrics.

```powershell
go run ./examples/extensions -catalog
go run ./examples/extensions -describe example.counter-panel
```

## Business and media widgets

Import `github.com/archeopternix/goyui/business` for business widgets and `github.com/archeopternix/goyui/media` for media widgets. `yui.RegisterBuiltins` includes both groups in the catalog. Use `business.Register` or `media.Register` when registering a group separately.

Use `yui.IntegerField` for bounded integers. Pass the application and a context to lookup and playback components such as `business.LookupField` and `media.VideoPlayer`.

`DecimalField` and `CurrencyField` use exact decimal values with a dot or comma separator. `PercentageField` uses percentage points. Date fields use calendar dates without time zones. Keep password values out of application logs.

Use `DecodeImage`, `ImageHistogram`, `AdjustImage`, and `ReadWaveform` with explicit resource limits. `AudioPlayer` and `VideoPlayer` take a host-provided `MediaTransport` for decoding and output. GoYUI provides transport controls and video frame rendering.

See the package documentation for composition, state, and widget usage. [GoYUI](doc.go) · [Business](business/doc.go) · [Media](media/doc.go)

## Widget list

Each widget has a reference page in [docs/](docs/) and a runnable example in [examples/](examples/). Entries link to the reference section and the example.

### Business

- [Address form](docs/business.md#address-form) · [example](examples/business/address-form/main.go)
- [Auto-complete](docs/business.md#auto-complete) · [example](examples/business/auto-complete/main.go)
- [Currency field](docs/business.md#currency-field) · [example](examples/business/currency-field/main.go)
- [Date field](docs/business.md#date-field) · [example](examples/business/date-field/main.go)
- [Date range field](docs/business.md#date-range-field) · [example](examples/business/date-range-field/main.go)
- [Decimal field](docs/business.md#decimal-field) · [example](examples/business/decimal-field/main.go)
- [Editable data table](docs/business.md#editable-data-table) · [example](examples/business/editable-data-table/main.go)
- [Email field](docs/business.md#email-field) · [example](examples/business/email-field/main.go)
- [Filter bar](docs/business.md#filter-bar) · [example](examples/business/filter-bar/main.go)
- [Form](docs/business.md#form) · [example](examples/business/form/main.go)
- [Form field](docs/business.md#form-field) · [example](examples/business/form-field/main.go)
- [Kanban board](docs/business.md#kanban-board) · [example](examples/business/kanban-board/main.go)
- [Lookup field](docs/business.md#lookup-field) · [example](examples/business/lookup-field/main.go)
- [Master detail](docs/business.md#master-detail) · [example](examples/business/master-detail/main.go)
- [Multi-select](docs/business.md#multi-select) · [example](examples/business/multi-select/main.go)
- [Pagination](docs/business.md#pagination) · [example](examples/business/pagination/main.go)
- [Password field](docs/business.md#password-field) · [example](examples/business/password-field/main.go)
- [Percentage field](docs/business.md#percentage-field) · [example](examples/business/percentage-field/main.go)
- [Validation summary](docs/business.md#validation-summary) · [example](examples/business/validation-summary/main.go)

### Components

- [Code block](docs/components.md#code-block) · [example](examples/components/code-block/main.go)
- [Directory picker](docs/components.md#directory-picker) · [example](examples/components/directory-picker/main.go)
- [File drop](docs/components.md#file-drop) · [example](examples/components/file-drop/main.go)
- [File picker](docs/components.md#file-picker) · [example](examples/components/file-picker/main.go)
- [Job actions](docs/components.md#job-actions) · [example](examples/components/job-actions/main.go)
- [Job progress](docs/components.md#job-progress) · [example](examples/components/job-progress/main.go)
- [Log viewer](docs/components.md#log-viewer) · [example](examples/components/log-viewer/main.go)
- [Markdown viewer](docs/components.md#markdown-viewer) · [example](examples/components/markdown-viewer/main.go)
- [Notification](docs/components.md#notification) · [example](examples/components/notification/main.go)
- [Search box](docs/components.md#search-box) · [example](examples/components/search-box/main.go)
- [Settings panel](docs/components.md#settings-panel) · [example](examples/components/settings-panel/main.go)
- [Status bar](docs/components.md#status-bar) · [example](examples/components/status-bar/main.go)
- [Toast](docs/components.md#toast) · [example](examples/components/toast/main.go)
- [Wizard](docs/components.md#wizard) · [example](examples/components/wizard/main.go)

### Display

- [Badge](docs/display.md#badge) · [example](examples/display/badge/main.go)
- [Chip](docs/display.md#chip) · [example](examples/display/chip/main.go)
- [Data table](docs/display.md#data-table) · [example](examples/display/data-table/main.go)
- [GPU view](docs/display.md#gpu-view) · [example](examples/display/gpu-view/main.go)
- [Grid view](docs/display.md#grid-view) · [example](examples/display/grid-view/main.go)
- [Image](docs/display.md#image) · [example](examples/display/image/main.go)
- [Line chart](docs/display.md#line-chart) · [example](examples/display/line-chart/main.go)
- [List](docs/display.md#list) · [example](examples/display/list/main.go)
- [Progress bar](docs/display.md#progress-bar) · [example](examples/display/progress-bar/main.go)
- [Progress indicator](docs/display.md#progress-indicator) · [example](examples/display/progress-indicator/main.go)
- [Text](docs/display.md#text) · [example](examples/display/text/main.go)

### Inputs

- [Button](docs/inputs.md#button) · [example](examples/inputs/button/main.go)
- [Checkbox](docs/inputs.md#checkbox) · [example](examples/inputs/checkbox/main.go)
- [Dropdown](docs/inputs.md#dropdown) · [example](examples/inputs/dropdown/main.go)
- [Integer field](docs/inputs.md#integer-field) · [example](examples/inputs/integer-field/main.go)
- [Radio](docs/inputs.md#radio) · [example](examples/inputs/radio/main.go)
- [Slider](docs/inputs.md#slider) · [example](examples/inputs/slider/main.go)
- [Text area](docs/inputs.md#text-area) · [example](examples/inputs/text-area/main.go)
- [Text field](docs/inputs.md#text-field) · [example](examples/inputs/text-field/main.go)

### Layout

- [Box](docs/layout.md#box) · [example](examples/layout/box/main.go)
- [Column](docs/layout.md#column) · [example](examples/layout/column/main.go)
- [Expanded](docs/layout.md#expanded) · [example](examples/layout/expanded/main.go)
- [Flex](docs/layout.md#flex) · [example](examples/layout/flex/main.go)
- [Grid](docs/layout.md#grid) · [example](examples/layout/grid/main.go)
- [Panel](docs/layout.md#panel) · [example](examples/layout/panel/main.go)
- [Repaint boundary](docs/layout.md#repaint-boundary) · [example](examples/layout/repaint-boundary/main.go)
- [Row](docs/layout.md#row) · [example](examples/layout/row/main.go)
- [Scroll view](docs/layout.md#scroll-view) · [example](examples/layout/scroll-view/main.go)
- [Separator](docs/layout.md#separator) · [example](examples/layout/separator/main.go)
- [Stack](docs/layout.md#stack) · [example](examples/layout/stack/main.go)

### Media

- [Audio player](docs/media.md#audio-player) · [example](examples/media/audio-player/main.go)
- [Audio waveform](docs/media.md#audio-waveform) · [example](examples/media/audio-waveform/main.go)
- [Color adjustment](docs/media.md#color-adjustment) · [example](examples/media/color-adjustment/main.go)
- [Crop editor](docs/media.md#crop-editor) · [example](examples/media/crop-editor/main.go)
- [Histogram](docs/media.md#histogram) · [example](examples/media/histogram/main.go)
- [Image comparison](docs/media.md#image-comparison) · [example](examples/media/image-comparison/main.go)
- [Image gallery](docs/media.md#image-gallery) · [example](examples/media/image-gallery/main.go)
- [Image viewer](docs/media.md#image-viewer) · [example](examples/media/image-viewer/main.go)
- [Thumbnail](docs/media.md#thumbnail) · [example](examples/media/thumbnail/main.go)
- [Timeline](docs/media.md#timeline) · [example](examples/media/timeline/main.go)
- [Video player](docs/media.md#video-player) · [example](examples/media/video-player/main.go)

### Navigation

- [Collapsible](docs/navigation.md#collapsible) · [example](examples/navigation/collapsible/main.go)
- [Dialog](docs/navigation.md#dialog) · [example](examples/navigation/dialog/main.go)
- [Dock](docs/navigation.md#dock) · [example](examples/navigation/dock/main.go)
- [Menu](docs/navigation.md#menu) · [example](examples/navigation/menu/main.go)
- [Popover](docs/navigation.md#popover) · [example](examples/navigation/popover/main.go)
- [Split](docs/navigation.md#split) · [example](examples/navigation/split/main.go)
- [Stripe](docs/navigation.md#stripe) · [example](examples/navigation/stripe/main.go)
- [Tabs](docs/navigation.md#tabs) · [example](examples/navigation/tabs/main.go)
- [Toolbar](docs/navigation.md#toolbar) · [example](examples/navigation/toolbar/main.go)
- [Tree](docs/navigation.md#tree) · [example](examples/navigation/tree/main.go)
