# GoYUI Studio

Studio includes twelve native pages. Search filters the navigation tree and the Overview catalog. The inspector follows the active demo and moves into a tab on narrow windows. The Go tab shows and copies the corresponding source from this package.

The [showcase command](doc.go) contains Studio's demos and embedded assets. Studio uses public GoYUI packages for native widgets, themes, layout, and platform services.

## Build and run

From the repository root with Go 1.27.3 and Git:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File ./scripts/build-showcase.ps1
.\dist\goyui-studio.exe
```

The script can be called by absolute path from another working directory. Use `-OutputPath` to override the default binary. It builds for the host with CGO disabled. On Windows it applies the [close-veto patch](../../docs/backend-capabilities.md) to the pinned GoGPU v0.54.1. Use `pwsh -File ./scripts/build-showcase.ps1` on Linux or macOS with PowerShell installed.

## Coverage

The Overview derives coverage from the demo and shell declarations. The catalog contains 51 demonstrations across the 52 IDs in the v1.5 inventory. TitleBar remains planned because Studio's current GoYUI runtime has a single UI window surface. YAML and JSON previews and schema export depend on optional declarative tooling.

The Documentation tab reads descriptions, Fluent examples, properties, events, and limitations from the native widget registry. Overview documentation also includes the shell. LogPreview links to LogViewer. Widget registry provides a searchable table and category tree with native Markdown documentation, indented lists, scrollable code blocks, and inert external links. It includes the optional Business and Media descriptors alongside the core catalog.

Input controls includes a multiline notes field. Edit or paste several lines and use Reset to restore the initial text.

Data explorer uses 10,000 synthetic products and shares selection by ID across a virtual list, grid, tree, and sortable table. Click to select one product, use Ctrl+click or Ctrl+Space to toggle a product, and use Shift+click or Shift+Space to extend a range. Arrow keys move the focus cursor. File explorer previews embedded fixtures and lets users explicitly pick or drop a text or Markdown file and select an output directory. Cancel preserves the previous path. Selection events show basenames in the monitor.

Navigation demonstrates tabs, split panes, collapsible sections, command menus, a vertical stripe, and docking. In Dialogs and feedback, modal dialogs stay open when the backdrop is clicked and close through their actions or Escape. Notifications use blue for Info, yellow for Warning, and red for Error. The page also includes an anchored popover and a three-item toast queue. Charts uses a bounded synthetic series with sampling controls and can pause when leaving the page.

Forms and settings includes a sample settings form and a three-step wizard with validation. Graphics and rendering compares cached and uncached subtrees, then draws a GPU triangle with animate, pause and resize controls. The page reports when the renderer cannot provide a GPU texture.

The theme selector supports Fluent, Material, Cupertino, and DevTools in light and dark modes. GoYUI uses design-system painters where available and applies the selected palette to shared painters. Switching themes remounts the shell and preserves the active demo, its values, the event monitor, and the log viewer's page.

The job works on synthetic items, defaults to 50 at 60 ms each, and can fail at item 20. Simulate validates options and writes the plan to the temporary log. The file-backed viewer supports bounded paging, live tail, page copy, and whole-log copy up to 4 MiB. Studio removes the log when it exits. The Windows close guard requests cancellation and keeps the window open until the user closes it again.

## Verification

On 2026-12-06, all twelve pages opened in the native Windows amd64 build with Go 1.27.3, patched GoGPU v0.54.1, GoGPU/UI v0.1.55, and Vulkan. GUI checks covered shared data selection, table sorting, grid rendering, an empty filter, docking, dialog cancellation and confirmation, popover dismissal, toast expiry, chart sampling, wizard validation and completion, registry filtering, and GPU animation, pause, resize and repaint invalidation.

The CGO-disabled build, `go vet ./...`, `go test ./...` and `go mod verify` passed. Linux amd64 and macOS arm64 cross-builds passed. GUI behavior on those platforms and screen-reader announcements remain unverified. The Navigation demo supports keyboard activation through focused controls. Dedicated command shortcuts remain open.

On 2026-12-05, the public API migration was exercised on Windows amd64 with the same pinned backend and toolchain. Checks covered page navigation, Unicode notes and reset, theme switching with retained values, toolbar commands, both splitters, the narrow inspector, exact source clipboard contents, event display, file drop delivery, and job simulation, failure, retry, paging, close veto, and log cleanup.

On 2026-12-04, Studio was exercised on Windows amd64 with Go 1.27.3, patched GoGPU v0.54.1, GoGPU/UI v0.1.55, and Vulkan. The native checks covered catalog search and chips, keyboard navigation, source and documentation tabs, live input and layout validation, independent pane resizing, the stack action and nested scrolling, theme changes and reset, the narrow inspector, event pause, simulation, success, injected failure, retry, log paging, and cancellation and log cleanup on close. The build, `go vet ./...`, and `go mod verify` passed. CGO-disabled cross-builds passed for Linux amd64 and macOS arm64. GUI behavior on those platforms, screen-reader announcements, and clipboard contents were unverified.

The embedded [Overview artwork](assets/overview.png) was generated with the built-in ImageGen tool. The prompt was “Use case: product-mockup. Asset type: embedded wide artwork for the Overview of a native desktop widget studio. Create an original macro studio photograph of a few geometric objects milled from translucent teal glass and brushed steel, arranged on a deep ink-blue work surface with fine shadow detail. Wide editorial framing, spare composition, crisp softly diffused light, calm and precise. No text, numbers, logos, mock interface, people, or watermarks.”
