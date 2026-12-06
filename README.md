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

Use `TextArea("Notes", notes)` for a multiline string binding. It supports keyboard selection, clipboard shortcuts, and scrolling.

[GoYUI Studio](examples/showcase/README.md) demonstrates native controls, data views, file and job workflows, and GPU rendering through the public GoYUI API. The [backend feasibility report](docs/backend-capabilities.md) records the verified GoGPU capabilities on Windows.

## File-job example

On Windows, run the example from the repository root with the close-veto patch:

```powershell
go run ./internal/cmd/gogpu-patch run ./examples/filejob
```

Choose a text or Markdown file and an output directory. You can also drop the input on the window. Simulate validates the inputs and logs the plan. Start runs a mock job. Try Cancel, inject a failure at item 20, or request a window close during a run. Close again after cancellation completes. The log shows the five latest entries and supports paging, live tail, copying the displayed page, and whole-log copy up to 4 MiB. The example creates a temporary log and removes it on exit.

Applications can build this workflow with `FilePicker`, `DirectoryPicker`, `NewJob`, `JobActions`, `JobProgress`, and `LogViewer`. Native picker calls are enabled on Windows and macOS. The example uses simulated work and leaves the chosen output directory untouched.

## Widget extensions

The [extensions example](examples/extensions) registers a composite and a native GoGPU-backed widget from a separate package. Export the application's catalog or render a widget's Markdown reference from the same registered descriptors.

```powershell
go run ./examples/extensions -catalog
go run ./examples/extensions -describe example.counter-panel
```

## Optional business and media widgets

The public API includes 20 business widgets for typed forms, validation, lookup, editable data and Kanban, and 11 media widgets for image workflows, timelines, waveforms and playback controls. Call `RegisterBusinessWidgets` or `RegisterMediaWidgets` to include their descriptors in a catalog. GoYUI Studio includes both inventories in its Widget registry page.

`DecimalField` and `CurrencyField` use exact decimal values with a dot or comma separator. `PercentageField` uses percentage points. Date fields use calendar dates without time zones. Keep password values out of application logs.

Use `DecodeImage`, `ImageHistogram`, `AdjustImage`, and `ReadWaveform` with explicit resource limits. `AudioPlayer` and `VideoPlayer` take a host-provided `MediaTransport` for decoding and output. GoYUI provides transport controls and video frame rendering.

## Native verification

The base workflow was exercised on Windows amd64 with Go 1.27.3, patched GoGPU v0.54.1, GoGPU/UI v0.1.55, and Vulkan. File Job opened the native file and folder dialogs, accepted a native file-drop message, rejected an unsupported extension, simulated a run, recovered from an injected failure, cancelled through its Cancel button and native close guard, and removed its temporary log on exit.

The Windows checks also covered picker cancellation, Unicode editing and programmatic reset, exact clipboard text across CRLF and UTF-8 page boundaries, the 4 MiB whole-log copy limit, log truncation, subscription disposal on root replacement, and native extension mounting and unmounting. CGO-disabled builds passed for Windows amd64, Linux amd64, and macOS arm64. Linux and macOS GUI behavior, Explorer drag gestures, high-DPI interactions, and screen-reader announcements remain unverified.

The optional inventory was exercised on Windows with validated form submission, password masking, lookup, a Kanban drop, calendar navigation, typed table edits, image cropping, waveform rendering, and playback controls using a sample transport.
