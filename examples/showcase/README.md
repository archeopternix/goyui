# GoYUI Studio

Studio is the native reference application for exploring the GoYUI widget catalog. Its twelve interactive demos use the public GoYUI API and pair a live preview with Go source and API documentation. [Showcase command](doc.go)

## Build and run

From the repository root with Go 1.27.3 and Git:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File ./scripts/build-showcase.ps1
.\dist\goyui-studio.exe
```

The script can be called by absolute path from another working directory. Use `-OutputPath` to override the default binary. It builds for the host with CGO disabled. On Windows it applies the [close-veto patch](../../docs/backend-capabilities.md) to the pinned GoGPU v0.54.1. Use `pwsh -File ./scripts/build-showcase.ps1` on Linux or macOS with PowerShell installed.

On Windows, set the desired profile, color mode, and density in Studio, then capture its client area as PNG. The capture prints the pixel dimensions and the monitor DPI for the selected window.

```powershell
Get-Process goyui-studio | Select-Object Id, MainWindowTitle
powershell -NoProfile -ExecutionPolicy Bypass -File ./scripts/capture-showcase.ps1 -ProcessId 1234 -OutputPath ./dist/studio-light.png
```

## Using Studio

- Search by demo or widget using the toolbar. Search filters the navigation tree and the Overview catalog. **Widgets → Catalog** returns to Overview.
- **Preview** hosts the active demo, **Go** shows its embedded source with a **Copy Go source** action, and **Documentation** shows the relevant registry references. Drag the pane dividers to resize navigation and the inspector. At widths below 1050 logical pixels, the inspector moves into an **Inspector** tab.
- Use Tab and Shift+Tab to move through focusable controls. Controls provide visible focus indicators and accessible labels.
- The profile selector starts on Windows 11 and also offers System, Fluent, Material, Cupertino, and DevTools. In **Input controls**, choose System, Light, or Dark mode, an accent, or a Windows 11 density. Appearance changes update the mounted controls and preserve the active demo and its bound values and selection. Use **Reset demo** in the toolbar or File menu to restore the active demo’s defaults. [Studio shell source](studio.go)

### Event monitor

Open the monitor with **Events** in the toolbar or **View → Toggle event monitor**. It retains the latest 1,000 records, newest first, and refreshes the display at most ten times per second. Each visible row shows a timestamp, sequence number, severity, demo, widget ID, action, and payload.

- Filter by widget ID or by Info, Warning, or Error severity.
- **Pause** freezes display updates while recording continues. **Resume** displays the latest matching records.
- Select a row and choose **Copy selected** to copy that record. **Clear** empties the retained history.

Demos use embedded fixtures and synthetic data. File and directory access in the File explorer demo starts with a picker selection or a file drop. Selection events record basenames, and the sample-name change event records a character count. [Monitor source](events.go)

## Demonstrations

| Page | What you can do |
|---|---|
| Overview | Browse the widget cards, search, and choose a category. The visible cards follow both filters and show each inventory entry’s coverage status. [Source](catalog.go) |
| Input controls | Edit and submit the sample name to see validation. Toggle the checkbox, select a radio option or format, and adjust the slider. Edit multiline notes and check that the read-only preview follows them. **Reset demo** restores the sample values. The gallery includes mixed selection, disabled controls, button variants, and long English and German labels. [Source](demo_input.go) |
| Layout playground | In the inspector, adjust padding, gap, grid columns, flex growth, alignment, and wrapping. **Apply layout** updates the preview for valid values. Resize and scroll the preview, and activate the stacked card to increment its badge. [Source](demo_layout.go) |
| Data explorer | Search 10,000 synthetic products, sort table columns, and select products across the virtual list, grid, tree, and table. Selection follows product IDs across views. Ctrl+click or Ctrl+Space toggles selection, Shift+click or Shift+Space extends a range, and arrow keys move the focus cursor. **Activate selected** reports the current selection. [Source](demo_data.go) |
| Navigation | Switch tabs, resize the split, expand or collapse Details, choose a stripe item, and run menu and toolbar commands. **Dock left**, **Dock right**, and **Undock** change where the tools panel appears. [Source](demo_navigation.go) |
| Dialogs and feedback | Open an alert, accept or cancel a confirmation, and open and dismiss the anchored popover. Use a modal’s actions or Escape to close it. Clicking its backdrop leaves it open. Acknowledge or dismiss a notification and exercise the three-item toast queue. [Source](demo_feedback.go) |
| Charts and progress | Start the synthetic feed, change its sampling rate, and pause it. The chart keeps up to 60 samples and the indicators show progress or activity. **Reset** clears the samples. Leaving the page pauses the feed. [Source](demo_charts.go) |
| File explorer | Browse embedded fixtures and inspect their previews. Pick or drop a text or Markdown file and choose an output directory. Cancelling either picker preserves the prior selection. [Source](demo_files.go) |
| Background jobs | **Simulate** validates options and logs the work it would perform. **Start**, **Cancel**, and **Retry** exercise the job with 50 synthetic items by default at 60 ms each and an optional failure at item 20. Browse bounded log pages, use live tail, and copy a page or the whole log up to 4 MiB. On Windows, closing during a job requests cancellation and keeps Studio open for a second close. Studio removes its temporary log on exit. [Source](demo_jobs.go) |
| Forms and settings | Apply or reset validated settings. Go through the three-step wizard, correct invalid entries before advancing, and finish or cancel it. [Source](demo_settings.go) |
| Graphics and rendering | Compare cached and uncached drawing, then animate, pause, or resize the GPU triangle. Studio reports when the renderer cannot supply a GPU texture. [Source](demo_graphics.go) |
| Widget registry | Search by descriptor ID, name, or category. Select a result in the table or category tree to read its Fluent example, properties, bindings, events, and platform limits. Markdown references support indented lists and scrollable code blocks. External links are inert. [Source](demo_registry.go) |

## Coverage and availability

**Overview** shows which inventory entries appear in the interactive demos or the Studio shell. It covers 51 of the 52 inventory entries. The remaining entry is TitleBar. Studio uses standard OS window decorations. [Coverage declarations](catalog.go)

**Widget registry** browses 83 native descriptors across Core, Business, and Media. The **Documentation** tab draws definitions from those same descriptors and includes shell references on Overview. **LogPreview** is a Studio inventory alias for the five latest entries shown by a closed LogViewer. Its API reference uses the `logviewer` descriptor. Use `go run ./examples/extensions -catalog` from the repository root to inspect a catalog export. The extensions command also registers its own example descriptors. [Native catalog usage](../../README.md#widget-extensions)

Studio provides Go source and native widget references. The **YAML** and **JSON** tabs are disabled, and Studio has no schema export command. Native file and directory pickers are available on Windows and macOS. [Backend capabilities](../../docs/backend-capabilities.md)

The embedded [Overview artwork](assets/overview.png) was generated with the built-in ImageGen tool. The prompt was “Use case: product-mockup. Asset type: embedded wide artwork for the Overview of a native desktop widget studio. Create an original macro studio photograph of a few geometric objects milled from translucent teal glass and brushed steel, arranged on a deep ink-blue work surface with fine shadow detail. Wide editorial framing, spare composition, crisp softly diffused light, calm and precise. No text, numbers, logos, mock interface, people, or watermarks.”
