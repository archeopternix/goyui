# GoYUI backend feasibility

The probe in `examples/backend-probe` exercises public upstream APIs directly. The root module pins Go 1.27.3, GoGPU v0.56.4, GoGPU/UI v0.1.58 and gg v0.52.12. GoGPU/UI requires GoGPU v0.56.4 and gg v0.52.11. All three are MIT-licensed.

## Run on Windows

From the repository root in PowerShell:

```powershell
go run ./internal/cmd/gogpu-patch run ./examples/backend-probe
```

To build an executable, use `build` in place of the second `run`. The command uses Git to apply the [close-veto patch](../patches/gogpu-v0.56.4-windows-close-veto.patch) to a temporary copy of GoGPU v0.56.4. It builds with CGO disabled and a temporary module file. The repository pins and module cache retain the original upstream files.

Edit the text, set it from the signal, and switch themes. Try both native pickers, then drop a file on the window. Start the job and let it complete, cancel it, or close the window while it runs. The probe displays only the basename of a selected or dropped path.

## Windows results

On 2026-12-19, the patched probe, Studio and the locally linked converter opened on Windows with the NVIDIA GeForce RTX 5070 Ti Vulkan backend and closed normally. The upstream minimum-size and close acceptance and rejection tests passed. After picker initialization, a converter resize request of 350 × 330 was constrained to 560 × 480. Windows applies these limits to the outer window. Live close cancellation during a job and the full DPI and accessibility matrix still need verification on these versions.

The table records the 2026-12-04 baseline with GoGPU v0.54.1, GoGPU/UI v0.1.55 and gg v0.52.6. Verified on 2026-12-04 with Go 1.27.3, Windows amd64 and the Vulkan backend on an NVIDIA GeForce RTX 5070 Ti. The CGO-disabled build and `go mod verify` passed. The CGO-disabled dependency listing reported no active Cgo files.

| Capability | Pinned public API | Observed behavior |
|---|---|---|
| Native window and rendering | `gogpu.NewApp`, `app.New`, `desktop.Run` | Opened, rendered the controls, and closed cleanly while idle. |
| Two-way binding | `state.NewSignal`, `textfield.ValueSignal`, `primitives.TextFn` | Typing updated the bound label. Setting the signal updated the field and the label. |
| Runtime theme | `App.SetTheme` with `material3.New` and `NewDark` | The window background and themed text changed to dark while the value was preserved. The probe uses the default painters for buttons and the text field. |
| File picker | `ShowOpenFileDialog` with `FileTypeFilter` | The Windows dialog opened, returned the selected Markdown file, and returned an empty result on cancel. |
| Directory picker | `ShowOpenFileDialog` with `FileDialogOptions.Directory` | The Windows folder dialog opened, returned the selected directory, and returned an empty result on cancel. |
| File drop | `desktop.Run`, `DndManager.RegisterTarget`, `dnd.KindFile` | A synthetic native `WM_DROPFILES` message reached the registered target and delivered one path. An Explorer gesture and high-DPI drop coordinates remain unverified. |
| Worker completion and cancellation | `App.RequestRedraw`, `App.OnUpdate`, `context.WithTimeout` | The worker sent a result through a buffered channel and woke the idle loop. The event loop updated the signal for both completion and cancellation. |
| Close veto | `App.OnSurfaceAvailable`, `PrimaryWindow().SetOnClose` | With the patch, the window stayed open through job cancellation, including two queued close requests during a job. A later idle close exited. GoGPU's two-window example also closed its secondary window while leaving the primary open. |

`App.Run` locks the calling goroutine to the OS thread. Call `desktop.Run` from the main goroutine. Window event callbacks and `OnUpdate` run on the window thread. Rendering and the application shutdown callback run on the render thread. The probe calls the native pickers from window callbacks so the Windows COM dialogs run on the window thread. The Linux backend can fall back to external executables, so the probe disables its picker buttons' native calls on Linux.

The unpatched Windows `WM_CLOSE` handler sets `shouldClose` before queuing the close event. The native loop exits when it sees that flag, even when the close callback returns false. The patch clears the flag on veto and keeps accepted closes on GoGPU's existing destruction path. Windows Studio builds that need the close guard use the patched build command until the fix is available in a compatible GoGPU release. [Windows message handler](https://github.com/gogpu/gogpu/blob/v0.56.4/internal/platform/platform_windows.go) · [Native run loop](https://github.com/gogpu/gogpu/blob/v0.56.4/app_run_native.go)

macOS, Linux, alternative Windows renderers, and the full Studio theme matrix remain unverified.

## Window appearance coverage

GoYUI resolves appearance per window. Mounted components and appearance-aware extensions read the same snapshot. GoGPU/UI owns interaction and accessibility events and paints most controls. Windows supplies native window chrome and compatible file dialogs.

| Area | Source and current limits |
|---|---|
| Core controls | Fluent, Material, Cupertino, and DevTools painters for buttons, fields, choice controls, badges, chips, tabs, dialogs, and scrollbars. Windows 11 uses adapted Fluent controls. Button, field, text-area, dropdown trigger, and panel metrics respond to Windows 11 density. Dropdown popup rows, scrollbar hit targets, and some tab sizing use GoGPU/UI geometry. |
| Windows preferences | Reads application color mode, DWM accent, high contrast, and client-area animation preferences. Watches the corresponding registry areas and refreshes on focus. DPI comes from the backend. System text scaling and verification of notification coverage while focused remain open. |
| Typography | Regular GoYUI text selects installed Segoe UI Variable, then Segoe UI, where the canvas can draw styled text. GoGPU/UI supplies fallback and currently owns the font metrics for editing and most control labels. Code and log text use the registered Go Mono font. |
| Progress and severity | Windows 11 uses a thin determinate track and a static activity arc under reduced motion. Semantic colors drive progress, notification severity, and application surfaces. |
| Navigation and data | Windows 11 uses neutral split, stripe, and grid styling. Its menus use GoGPU/UI's DevTools geometry with Windows colors. Line charts, trees, lists, tables, collapsibles, popovers, and docking use DevTools painters in that profile and a shared Material-geometry fallback with profile colors elsewhere. Data row sizes and virtualization use their existing backend and caller settings. |
| Business, media and extensions | Business components inherit their shared controls. Media plots use the active surface and accent, with source imagery and editing geometry supplied by the media. Native extensions opt in through `NativeWithAppearance`. |

The native catalog includes appearance descriptions for 83 built-in, business, and media IDs. Use `go run ./examples/extensions -catalog` to export the registry and `go run ./examples/extensions -describe panel` for one rendered entry. Studio uses the same descriptions.
