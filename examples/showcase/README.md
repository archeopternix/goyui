# GoYUI Studio

Studio includes Overview, Input controls, Layout playground, Background jobs, and File selection. Search filters the navigation tree and the Overview catalog. The inspector follows the active demo and moves into a tab on narrow windows. The Go tab shows and copies the corresponding source from this package.

Studio imports only the Go standard library and the public GoYUI package. GoYUI owns native widget construction, themes, layout, and platform services. Studio owns demo data, selection, and event history.

## Run on Windows

From the repository root with Go 1.27.3 and Git:

```powershell
go run ./internal/cmd/gogpu-patch run ./examples/showcase
```

The command builds with CGO disabled and applies the [Windows close-veto patch](../../docs/backend-capabilities.md) to the pinned GoGPU v0.54.1. For a compile check with upstream dependencies, set `CGO_ENABLED=0` and run `go build ./examples/showcase`.

## Coverage

The Overview reports 37 covered entries out of the 52 IDs in the v1.5 inventory. It derives 29 demonstrated entries, 8 partial entries, and 15 planned entries from the demo and shell declarations. The partial entries are TreeView, TabView, SplitView, Toolbar, Menu, Dialog, ListView, and SearchBox. YAML and JSON are disabled pending declarative tooling.

The Documentation tab reads descriptions, Fluent examples, properties, events, and limitations from the native widget registry. Overview documentation also includes the shell. LogPreview links to LogViewer, and the shell's SearchBox links to TextField.

Input controls includes a multiline notes field. Edit or paste several lines and use Reset to restore the initial text.

On File selection, choose or drop a text or Markdown file and select an output directory. Cancel preserves the previous path. Selection events show basenames in the monitor.

The theme selector supports Fluent, Material, Cupertino, and DevTools in light and dark modes. GoYUI uses design-system painters where available and applies the selected palette to shared painters. Switching themes remounts the shell and preserves the active demo, its values, the event monitor, and the log viewer's page.

The job works on synthetic items, defaults to 50 at 60 ms each, and can fail at item 20. Simulate validates options and writes the plan to the temporary log. The file-backed viewer supports bounded paging, live tail, page copy, and whole-log copy up to 4 MiB. Studio removes the log when it exits. The Windows close guard requests cancellation and keeps the window open until the user closes it again.

## Verification

On 2026-12-05, the public API migration was exercised on Windows amd64 with the same pinned backend and toolchain. Checks covered page navigation, Unicode notes and reset, theme switching with retained values, toolbar commands, both splitters, the narrow inspector, exact source clipboard contents, event display, file drop delivery, and job simulation, failure, retry, paging, close veto, and log cleanup.

On 2026-12-04, Studio was exercised on Windows amd64 with Go 1.27.3, patched GoGPU v0.54.1, GoGPU/UI v0.1.55, and Vulkan. The native checks covered catalog search and chips, keyboard navigation, source and documentation tabs, live input and layout validation, independent pane resizing, the stack action and nested scrolling, theme changes and reset, the narrow inspector, event pause, simulation, success, injected failure, retry, log paging, and cancellation and log cleanup on close. The build, `go vet ./...`, and `go mod verify` passed. CGO-disabled cross-builds passed for Linux amd64 and macOS arm64. GUI behavior on those platforms, screen-reader announcements, and clipboard contents were unverified.

The embedded [Overview artwork](assets/overview.png) was generated with the built-in ImageGen tool. The prompt was “Use case: product-mockup. Asset type: embedded wide artwork for the Overview of a native desktop widget studio. Create an original macro studio photograph of a few geometric objects milled from translucent teal glass and brushed steel, arranged on a deep ink-blue work surface with fine shadow detail. Wide editorial framing, spare composition, crisp softly diffused light, calm and precise. No text, numbers, logos, mock interface, people, or watermarks.”
