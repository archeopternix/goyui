# GoRAW Studio 2.0 implementation plan

Follow the [redesign concept](GoRAW-Studio-Redesign-Concept.md) for design, rendering, persistence and keyboard contracts. Phases 0–8 cover the initial release. Phase 9 is optional future work.

## Architecture

- Build the desktop UI in Go with GoYUI. Keep the existing Go build and VS Code F5 workflow.
- **Obtain explicit approval before adding direct GoGPU usage**, including native widget implementations that require it. This applies to work in GoYUI and GoRAW Studio. Identify the missing capability and explain why the public GoYUI API is insufficient.
- Reuse the RAW decoder, filters, calibration and export engine in `internal/studio`. Preserve the CLI and existing processing APIs.
- Keep the new shell behind `ui.v2` through phase 6. Preserve the existing desktop during migration. Follow §12 for moving or retiring batch controls in the new single-image workflow.
- Keep document state, parameter definitions, edit history, presets and export orchestration in GoRAW Studio. Prefer GoYUI for widgets that work independently of RAW processing and application state.

## Develop layout

```text
┌──────────────────────────────────────────────────────────────────────────┐
│ GoRAW · DSC_0421.ARW   Open   Undo Redo   Fit  1:1  Split  Preset  Export│
├───────────────────────────────────────────────┬────────┬─────────────────┤
│                                               │ Rail   │ EXPOSURE        │
│                                               │        │                 │
│       ORIGINAL        │       PREVIEW         │ Exp.   │ Exposure  +0.55 │
│                       │                       │        │ ─────────●───── │
│                       │                       │ Tone   │ Contrast    +12 │
│                       │                       │        │ ────────●────── │
│                       │                       │ Color  │ Highlights  -23 │
│                       │                       │        │ ─────●───────── │
│                       │                       │ WB     │                 │
│                       │                       │ …      │                 │
│                                               ├────────┴─────────────────┤
│                                               │ ▾ Undo history       3   │
│                                               │   Exposure        +0.55  │
│                                               │   Contrast          +12  │
│                                               │ ● Highlights        -23  │
├───────────────────────────────────────────────┴──────────────────────────┤
│ 6000 × 4000 · ISO 160 · 1/400 s · f/4.0              Ready        42%    │
└──────────────────────────────────────────────────────────────────────────┘
```

| Region | Dimensions and behavior |
|---|---|
| Window | Default 1600 × 1000 px, minimum 1180 × 760 px |
| Action bar | 52 px high |
| Canvas | Full height between action and status bars, minimum 560 × 420 px |
| Right panel | 380 px wide, with a 76 px filter rail and 304 px parameter panel |
| Undo history | Full right-panel width at the bottom, 160 px expanded, 24 px collapsed, independently scrollable |

**Undo history** shows the entry count in its header and highlights the current position. Selecting an entry restores that edit state. Collapsing the section preserves entries and cursor position. Undo and redo remain available from the action bar and keyboard.

The filter rail and parameter panel start directly below the action bar. Collapsing history returns space to both. Keep exactly one filter active and the canvas dimensions unchanged.

## GoYUI capability assessment

Source review compared the pinned GoYUI revision `c8aaeed68544` with the sibling checkout `../goyui` at `56451de`. The latter is not selected by `go.mod`. The findings below describe public APIs inspected in source. Visual fidelity and interaction performance still require runtime checks.

| Area | Existing GoYUI components | Assessment or proposed extension |
|---|---|---|
| Shell and layout | `Row`, `Column`, `Flex`, `Grid`, `NewRegion`, `StatusBar` | Check sizing, dark theme tokens, focus rings and typography |
| Action bar | `Toolbar`, `Button`, `Popover`, `Dropdown` | Evaluate a reusable icon button with tooltip, selected and disabled states |
| Filter rail | `ListWithSelection`, `Badge`, `Scroll` | Evaluate a vertical navigation rail with icons, labels, badges and exclusive selection |
| Parameters | `Slider`, `Checkbox`, `TypedTextField` | Evaluate a thin parameter slider with graded tracks, numeric entry, reset and gesture boundaries |
| Undo history | `Collapsible`, `ListWithSelection` | Reuse for selectable history entries inside a collapsible section |
| Comparison | `media.ImageViewer`, `media.ImageComparison` | Extend static comparison inputs for changing image buffers, shared zoom and pan, and divider clipping |
| Editing tools | `media.CropEditor` | Check crop support and use viewport pixel coordinates for sampling |
| Files and export | `FilePicker`, `DirectoryPicker`, `JobProgress`, `ProgressBar` | Reuse for selection and progress. Keep validation and encoding in the application |

For each gap, first try composing existing components. Propose a GoYUI extension when another application could use it without depending on GoRAW Studio types. Record the intended API, ownership and any direct GoGPU requirement before implementation. Obtain approval before substantial architectural or breaking changes.

## Implementation phases

Complete each phase's acceptance checks before starting the next. Use the concept's detailed checks with the amendments above. Record any unmet checks, missing fixtures or approvals. Do not create or modify tests without an explicit request.

### Phase 0 — GoYUI assessment

**Original source assessment.** The following decisions describe the baseline before the GoYUI extensions below.

| Area | Finding and implementation path |
|---|---|
| Theme and icons | The pin exposes `App.UseTheme` for profile, dark mode and accent. The checkout adds `UseAppearance`, `StyleOverrides`, `ButtonBuilder.Icon` and `Icon`. Evaluate a compatible GoYUI update before phase 1. Reuse those APIs for the palette and icon buttons. Check focus, hover, tooltip and selected states against §5 before proposing additional theme options. |
| Layout and history | Compose the rail from scrollable buttons with one selected filter ID. Use `Collapsible` with a bound boolean and `ListWithSelection` for the cursor. The title is a string and rows are strings. Refresh the count via a region and retain the existing string rows. Keep undo semantics in Studio. |
| Comparison | Both revisions of `media/images.go` take static images, use a 350 px comparison raster and rescale both inputs on split changes. Propose a GoYUI/media comparison view with observable buffers, viewport dimensions, shared zoom/pan and a draggable split. Clip cached images on movement. Studio owns rendering and cancellation. |
| Parameters | Both revisions expose a stepped `Slider` with change callbacks. Pointer tracking is internal. Propose optional gesture start/end callbacks and graded tracks in GoYUI. Compose numeric fields, resets and parameter formatting in Studio. |
| Tools | Reuse `media.CropEditor` where its coordinates match the document. Use ImageViewport.OnPick for image coordinates. Keep white balance, channel selection and LUT generation in Studio. |
| Commands | Existing `cmd/rawstudio/desktop.go` and `window.go` use GoGPU UI types for shortcuts, scrolling and pixel viewing. Leave legacy code intact. Request GoYUI key press/release bindings for shortcuts and hold-to-bypass. Use the shared media viewport for 1:1 viewing. |
| Processing | `studio.Base.Image` exposes `image.Image`. Verify linear float access in the existing decoder before phase 2. A linear float buffer cannot be assumed from this API. Use `App.Post` for completed previews and keep generation checks in Studio. |
| Export | Compose existing pickers, fields and progress widgets. Keep destination checks, cancellation and encoding in Studio. |

**Compatibility check** — With a temporary module replacement pointing to the sibling checkout, `CGO_ENABLED=0 go build ./cmd/rawstudio` passed. The checkout requests GoGPU v0.56.4 and UI v0.1.58, up from v0.54.1 and v0.1.55. Its Windows close-veto patch passed `git apply --check`. Runtime behavior and a patched build remain unverified.

**GoYUI implementation scope** — Internal GoGPU UI integration was approved for A, B and C only. The existing public components remain available. No GoRAW dependency update is included.

- **A — Desktop interaction.** Use WithShortcuts, BindShortcuts or WindowBuilder.Shortcuts, Tooltip, and ButtonBuilder.Selected or Toggle.
- **B — Media viewport.** Use media.ImageViewport for observable images, shared zoom and pan, comparison, pixel coordinates and overlays.
- **C — Sliders.** Use SliderWithOptions for gesture boundaries, fine adjustment, wheel input, reset and graded tracks.

Custom list rendering and editable curves are outside the GoYUI scope. Later Studio phases describe application work. See the [interaction example](../examples/interaction/main.go). Confirm styling, DPI and performance in Studio before adoption.

### Phase 1 — Shell and dark theme

Implement the dark tokens from §5, Develop and Export routes, action bar, empty canvas, filter rail, parameter panel and collapsible history and status bar. Use GoYUI for all UI elements. Preserve native window behavior.

**Acceptance** — Launch via F5 and the Windows build. Verify the shell renders without a blank window, matches the amended dimensions within 2 px and has no overlap at 1180 × 760. Check history both expanded and collapsed.

### Phase 2 — Canvas, comparison and loading

Load one image with an unsaved-changes guard. Prepare the base, pristine image and display proxies. Implement split and single views, divider dragging, labels, fit, 100%, synchronized zoom and pan.

**Acceptance** — Verify the §8 reference load target of 700 ms or less for a 24 MP ARW. Confirm the original remains unchanged, divider movement triggers zero filter renders and resizing causes no flicker.

### Phase 3 — Rendering and buffering

Cancel superseded work and discard stale results by generation. Use double buffering with a 1024 px maximum long edge during interaction and a 2560 px maximum after 120 ms idle. Keep the current frame visible until the next is ready.

**Acceptance** — Default settings reproduce the pristine frame. Verify at least 30 fps for single-filter draft interaction and no blank or torn frames across 1,000 updates.

### Phase 4 — Filter rail and controls

Implement sliders, graded sliders, selectors, toggles, readouts, curves and tools. Follow §7 in order across exposure, tone, color, presence, white balance, HSL, sharpen, noise, effects, curve, geometry and calibration.

**Acceptance** — Exactly one filter panel is active. Each parameter updates the preview within the specified frame budget. Verify formatting, double-click reset and Alt-reset.

### Phase 5 — Collapsible undo history

Coalesce each gesture into one entry. Share commands between the history list, action bar and shortcuts. Support direct jumps, truncate redo entries after a new edit and cap history at 500 entries.

**Acceptance** — Undoing 100 gestures restores the initial frame pixel for pixel. Jumping to entry 3 of 50 renders once. Collapsing and reopening preserves the cursor and selection.

### Phase 6 — Presets

Implement validated `.gorawpreset` persistence, parameter and history restoration, recent presets and dirty-state handling per §10.

**Acceptance** — Save, reset and reload restore the preview and history position exactly. Invalid files leave the current document unchanged.

### Phase 7 — Export

Build the separate Export page with destination validation, JPEG and 16-bit PNG options, background encoding, progress, cancellation, error handling and an open-folder action.

**Acceptance** — Verify JPEG quality 90 and 16-bit PNG output in the chosen directory. Invalid destinations disable export. Cancellation stops work within 200 ms.

### Phase 8 — Polish and final verification

Complete the §15 keyboard map, focus traversal, tooltips, control states, English string extraction, reduced motion, window and panel state persistence, and unsaved-changes protection. Update the README for the implemented workflow.

**Acceptance** — Complete the amended §14 checklist, including keyboard-only open, adjust, undo and export. Verify empty, loading, failure and cancellation states. Recheck F5 startup, the Windows build and existing CLI behavior.

### Phase 9 — Future enhancements

Consider an opt-in RGB histogram above the right-panel controls. The current `media.Histogram` displays one distribution. Assess a reusable GoYUI/media overlay with clipping indicators against the phase 9 contract in the concept.

**Acceptance** — Show the chart only when selected. Keep it collapsed by default, skip computation while hidden and refresh from the latest preview on expansion. No chart, placeholder, reserved space or bin computation is part of the phase 1–8 redesign.
