# GoYUI — Native Look & Feel Modernization
## Codex implementation instructions v1.0

Target: github.com/archeopternix/goyui, existing main branch. This is a modernization of the existing framework, not a rewrite. Preserve the public Fluent API, registry, bindings, jobs, widget metadata and external extension contracts. Windows 11 is the first visual reference; macOS and Linux are subsequent profiles. The goal is system-like GPU-rendered controls, not a claim that they are actual WinUI/AppKit widgets.

## 1. Baseline and investigation

Read README.md, go.mod, window.go, app.go, component.go, controls.go, inputs.go, display.go, textarea.go, composition.go, navigation.go, data_views.go, dialogs.go, picker.go, log.go, rendering.go, studio_components.go, business/, media/, examples/, internal/ and patches/. Inspect the existing showcase entry point and build instructions. The inspected go.mod used Go 1.27.3 and github.com/gogpu/ui v0.1.55; verify the checkout and pin the actual compatible backend. Do not upgrade dependencies blindly.

Confirmed findings from the previous source inspection:
- window.go: Theme.resolveMode selects separate button/field painters; checkbox/dropdown can fall back to Material 3. A Material palette is recolored for other themes.
- display.go: Badge, Chip and Indicator explicitly use Material 3 painters.
- textarea.go: custom renderer uses fixed font size 14, padding 7 and radius 4.
- composition.go: Panel defaults to padding 12, border 1 and radius 6.
- controls.go: existing painter injection is a useful extension point.
- app.go: inspect SetTheme, contentStyle and mount/redraw path for runtime appearance updates.

Before coding, inventory every widget from the actual registry, record its rendering source (GoGPU painter, composite or custom), geometry source, state support, accessibility and platform limitations. Record screenshots of the current showcase if running on Windows is possible. Do not report unobserved screenshots as tested.

## 2. Architectural constraints

- Pure Go, CGO_ENABLED=0, no browser/WebView, no external runtime executables; native OS APIs are allowed through existing pure-Go bridges.
- Prefer existing GoGPU layout, painter and event facilities. No independent rendering engine or duplicate widget behavior.
- Keep concrete structs, small functions, explicit dependencies and typed public APIs; no global mutable theme singleton, DI framework or reflection in new runtime code.
- Existing Theme(Fluent), Theme(Material), Theme(Cupertino), Theme(DevTools) remain source-compatible. Preserve their documented semantics. System appearance can become the default only after documenting the migration; explicit themes always win.
- Do not require YAML or JSON dependencies for Fluent-only applications. Update metadata, generated docs/schema where applicable through existing generators only.
- Follow project Go conventions. Do not introduce new automated test suites unless requested; use compile checks and a manual/visual acceptance matrix. Optional screenshot capture tooling is developer-only.

## 3. Target design architecture

Separate control behavior from visual styling. Introduce a small typed design model, ideally design/ if import boundaries permit; otherwise keep it in the existing package until a separate package pays off. Platform code belongs behind build-tagged internal/platform files. Do not create a file per token merely for symmetry.

DesignSystem contains semantic colors, typography, spacing, control metrics, shapes, motion, elevation and icon roles. Resolve a complete immutable appearance snapshot per application/window; use an explicit generation/version if cached. Include normal, hover, pressed, focused, disabled, selected, invalid and read-only state resolution. Use semantic roles (surface, elevated surface, text, muted text, outline, accent, on-accent, error, selection, focus ring) rather than literal colors in widget code. State combinations have documented precedence: disabled suppresses interaction; invalid and keyboard focus remain distinguishable; selected is independent of hover where supported.

Keep layout geometry and painting consistent: the same tokens must drive measurement, padding, hit targets, clipping and drawing. Explicit application-supplied sizes and styling override defaults, not vice versa. Distinguish logical DIP from physical pixels; scale once at the backend boundary.

Suggested API (adapt to actual code, do not add redundant aliases):
```go
yui.Window("DV Split").
    Appearance(yui.System).
    ColorMode(yui.SystemMode).
    Accent(yui.SystemAccent).
    Density(yui.Compact)
```
An explicit Windows11, Modern or other profile should be possible. Existing Theme methods can delegate internally. Avoid identifier collisions with existing types/constants. Expose a read-only appearance context to custom widgets; provide documented semantic tokens and a style resolver rather than requiring access to private painters.

## 4. Windows-first visual specification

Use Microsoft WinUI Gallery and Windows design guidelines as references:
- https://learn.microsoft.com/en-us/windows/apps/design/
- https://github.com/microsoft/WinUI-Gallery

Start with Segoe UI Variable when installed; fallback to Segoe UI and then the backend's usable sans-serif. Use a platform-appropriate monospace family for logs. Never redistribute proprietary system fonts. Verify actual font discovery, shaping, fallback and DPI support; do not assume naming a font selects it.

Initial logical-pixel targets (not normative WinUI measurements): body 14, caption 12, heading 20; standard control height 32, compact 28, comfortable 40; checkbox indicator 20; control radius 4, card radius 8; gaps 4/8/12/16/24; page padding 24; border 1; motion 120–200 ms when supported. Measure against references and adjust centrally. Ensure controls do not clip at high text scale. Prefer neutral surfaces, subtle dividers, one accent, modest corner rounding, visible focus, and limited shadows. Avoid excessive cards, huge buttons, pill-shaped default controls and unnecessary gradients. No fake acrylic/Mica effects; use OS window composition only if supported and useful.

Light/dark and high-contrast variants must have readable text, borders, selection and focus. Aim for WCAG AA contrast as a practical benchmark (4.5:1 normal text, 3:1 relevant non-text controls); disabled elements are treated separately. Honor reduced motion.

## 5. Painter strategy

Audit GoGPU painters against references. Reuse an existing painter if it matches behavior and geometry. If it lacks theme-specific metrics, first assess upstream improvement or a thin adapter. Write a custom painter only when necessary. Never silently mix a Material geometry with Windows colors: explicit fallback must be recorded in the coverage report. Preserve current Material, Cupertino and DevTools profiles while removing unintended cross-theme styling. For unsupported profiles use a documented neutral fallback, not a false native claim.

Replace the fixed Material painters in display.go; route Badge, Chip and Indicator through resolved style. Replace fixed text area and panel metrics with tokens; audit custom Draw/Layout methods and hard-coded colors in all packages. Keep intentionally fixed content dimensions (image aspect ratio, chart data geometry) separate from theme styling. Theme changes should invalidate appearance-dependent measurement and drawing while preserving binding values, focus where possible, selection, scroll and running jobs. If remount is required, restore state and dispose old subscriptions; UI updates must run through existing UI-thread dispatch.

## 6. Widget action matrix

| Widget/group | Required changes | Priority |
|---|---|---|
| Button, icon button | neutral/primary/destructive styles, consistent height, padding, focus, hover/pressed/disabled | P1 |
| TextField, password and typed fields | font, field border, caret, selection, placeholder, validation, read-only; preserve IME | P1 |
| TextArea | remove fixed metrics, multiline selection/caret, scrolling, focus, IME capability audit | P1 |
| Checkbox, Radio | system-like indicator geometry, checkmark, mixed/selected/disabled states, keyboard | P1 |
| Dropdown | field metrics, chevron, popup elevation, active row, keyboard, clipping near window edges | P1 |
| Slider | track, thumb, hit target, keyboard steps, focus, disabled | P1 |
| ProgressBar, Indicator | thin track, determinate/indeterminate, reduced motion | P1 |
| ScrollView/scrollbars | platform-appropriate track/thumb, drag, wheel, keyboard; auto-hide only if supported | P1 |
| Dialog, Popover | padding, placement, platform button order, default/cancel, focus restore | P1 |
| FilePicker, DirectoryPicker, FileDropZone | consistent composed controls, native dialogs, drop states, errors | P1 |
| Box, Panel, Row, Column, Grid, Stack, Expanded | semantic surfaces, spacing and borders, preserve layout behavior | P1 |
| Text, Image | font roles, fallback, clipping and optional radius; preserve media aspect | P1 |
| JobActions, JobProgress, LogPreview, LogViewer, StatusBar | compact consistent controls, monospace logs, status roles, keep cancel behavior | P1 |
| TabView, SplitView, Collapsible, Docking, Stripe | selection, separators, resize hit zones, keyboard, active states | P2 |
| Menu, Toolbar, TitleBar | icon alignment, shortcuts, hover, popup spacing, prefer OS title bar | P2 |
| ListView, GridView, TreeView, DataTable | row density, selection, headers, sort icons, virtual scrolling | P2 |
| Badge, Chip | profile-specific shape, colors, selection, accessible labels | P2 |
| Notification, Toast, SearchBox, SettingsPanel, Wizard | consistent semantic roles, motion, focus and spacing | P2 |
| LineChart, GPUView, RepaintBoundary | themed axes/text where relevant; preserve rendering and caching | P2 |
| MarkdownViewer, business and media widgets | use semantic tokens and shared controls; inventory every registered widget | P2 |

Map names to actual registry IDs; a planned widget is not an implemented widget. No unrelated widget creation in this task.

## 7. OS integration

Resolve system preferences via an explicit platform provider: color mode, accent, DPI/text scaling, font roles, high contrast and reduced motion. Use capability flags and reliable neutral defaults for unavailable signals. Respect explicit user overrides. Handle changes on the UI thread; unsubscribe platform notifications when the last window closes. Avoid polling on each frame.

Windows: prefer native window chrome, existing GoGPU native file/directory dialog integration, clipboard and drag/drop. Evaluate supported Windows settings APIs, DWM and UxTheme via pure-Go calls; do not rely on undocumented dark-mode ordinals or assume UxTheme reproduces WinUI. Honor per-monitor DPI through backend support. Native file dialogs and OS chrome are real system UI; GPU-painted controls are approximations.

macOS: later profile based on AppKit desktop controls and Apple HIG, not iOS Cupertino alone. Linux: later Adwaita profile, with KDE/Breeze optional; Linux does not have one universal native theme. Document Wayland/X11 and native dialog capability gaps rather than adding CGO or external helper processes. References: https://developer.apple.com/design/human-interface-guidelines/ and https://developer.gnome.org/hig/.

## 8. Extension contract and documentation

External widgets must receive the same resolved appearance as built-ins and use the same semantic roles. Preserve existing WidgetSpec and registry APIs; add optional appearance capability metadata only if useful. Standard widget documentation should show supported profiles, size variants, state coverage, known fallbacks and example Fluent code. Update schema only for actual supported declarative properties. Keep docs generation deterministic. Do not create a parallel widget registry or hand-maintained duplicate catalog.

## 9. Showcase and visual verification

Extend the existing GoYUI Studio/showcase rather than building a new demo shell. Provide a visual gallery with controls grouped by type, theme and density selectors, light/dark/system mode, accent selection, and a state matrix for normal, hover, pressed, focused, disabled, selected, error and read-only where applicable. Show real interactive controls, not static drawings. Include long labels, German/English strings, high DPI and narrow window widths.

Add a deterministic visual capture workflow if the backend supports it; capture reference images on Windows at 100%, 125%, 150% and 200% DPI, light and dark, standard and compact. If offscreen rendering cannot reproduce font or OS appearance, use manual screenshots instead. Store only intentional, reviewed reference images; report platform, backend version, font and scale. Compare side-by-side with WinUI Gallery, not pixel-exact parity across OS versions. Check clipping, contrast, focus visibility, row alignment and layout stability. Keyboard navigation, text editing, dropdown selection, resizing, file dialog cancellation and background job cancellation must continue to work.

## 10. Implementation sequence

1. Baseline inventory and capability spike; establish actual API and visual evidence.
2. Introduce appearance tokens and compatibility mapping; migrate window/app resolution and custom widget context.
3. Modernize P1 controls and text/layout paths. Verify actual layout and painter geometry together.
4. Implement Windows system appearance integration and native dialog audit. Keep unsupported functionality explicit.
5. Modernize P2 widgets and external extension styling; eliminate accidental cross-profile fallbacks.
6. Extend showcase, generate docs, capture visual evidence and migrate one existing app (dvsplit) only as a separate task/repository change with authorization.
7. Document remaining backend gaps and upstream candidates. macOS/Linux profiles follow only after Windows acceptance.

## 11. Build and acceptance

Run gofmt on changed Go files and go build ./... with CGO_ENABLED=0 on the actual supported toolchain. On Windows PowerShell use $env:CGO_ENABLED = "0"; go build ./... . Build the existing showcase using its discovered entry point; check available cross-platform builds without claiming runtime verification. Do not add new tests unless asked. Do not run external package generation scripts indiscriminately. Keep generated output in sync using documented local tooling.

Definition of done:
- Existing public API and application behavior are preserved or migration is explicitly documented.
- Every currently registered widget has an appearance coverage entry; all P1 widgets are visually reviewed on Windows or explicitly marked blocked.
- No undocumented mixed-theme painter or unexplained fixed theme metrics in audited paths.
- Theme/density changes preserve application state and do not leak subscriptions.
- Standard controls have consistent font, geometry, focus and interaction feedback; no clipping at reviewed DPI/text scales.
- Pure-Go builds pass; unsupported OS capabilities have documented fallbacks.
- Showcase and generated widget docs reflect actual behavior.
- Final implementation report lists changed files, commands/results, visual evidence, unresolved issues and deviations. Never claim successful builds or screenshots that were not performed.

## 12. Effort and scope

Indicative estimate, not a commitment: design architecture 2–3 PT; tokens/fonts 1–2; Windows painters 4–7; custom widgets 3–5; OS integration 2–4; showcase/visual QA 2–4; total 14–25 person-days. macOS +5–10 and Linux +5–8 are separate unverified estimates. Backend constraints may change these figures.

Do not rewrite GoGPU, build a second GUI engine, introduce true native controls for all platforms, or add unrelated widget features. Prefer upstream contributions for general painter/metric fixes when feasible, but do not modify upstream repositories without explicit authorization.
