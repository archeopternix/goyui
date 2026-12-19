# GoYUI design delta

Extend GoYUI’s existing controls and add reusable presentation components. Keep wizard state, navigation and conversion logic in the converter. Preserve public APIs and default appearance. All dimensions use logical pixels. New API names are proposals.

The converter’s `codex_design_spec.md` and `design_proposal_mockup.png` are external design references. Use the mockup for light mode, subject to the typography and accessibility decisions below.

## Approved decisions

| ID | Choice | Scope |
|---|---|---|
| D1 | B | Upgrade backend dependencies for required capabilities. Review compatibility before adopting new versions. |
| D2 | B | Support regular and bold only. Omit tracking. |
| D3 | C | Use installed system fonts through existing support, with backend fallback. No additional bundled or application-supplied fonts. |
| D4 | A | Resolve optional, structured style overrides through the existing appearance system. |
| D5 | A | Support monochrome masks and full-color images. Reuse upstream SVG support where suitable. |
| D6 | Omitted | Keep existing Enter, shortcut, focus and modal behavior. |
| D7 | A | Use virtualized read-only rows with shared column sizing. Leave DataTable unchanged. |
| D8 | Adopted | Use accessible contrast, system theme preferences and reduced motion. |
| Window sizing | Included | Add `WindowBuilder.MinSize(width, height)` for both new and preinitialized hosts. |

**Approval boundary.** Ask for explicit approval before implementing any new native behavior outside [GoGPU](https://github.com/gogpu/gogpu/). This includes platform-specific font discovery, input hooks and window workarounds. The dependency upgrade does not waive this requirement.

## Phase 0 — Backend feasibility (source review complete)

Reviewed [GoYUI 43f749b](https://github.com/archeopternix/goyui/tree/43f749b69935d7bff2cc3dafbedfaa129a219efc) with GoGPU v0.54.1, GoGPU/UI v0.1.55 and gg v0.52.6. These are the review baseline. Upgrade versions remain to be selected.

The canvas supports styled text measurement and drawing. Button layout estimates label width, text fields calculate their own editing geometry, and the virtualized list accepts widget builders. GoGPU provides minimum sizing at creation and through `App.SetMinSize`. Runtime rendering, font fallback and DPI behavior still need verification.

## What already works

| Requirement | Existing goyui support | Application work |
|---|---|---|
| Native window, header and fixed footer | Window, Column, Expanded, Scroll, Row, Box, Separator | Use 16 px margins, a fixed header and footer, and a scrolling middle. Reserve three equal footer slots, including empty slots. |
| Cards, responsive rows and headings | Box with border, radius and padding, Flex, Text with Size and Bold | Compose project and export summaries, headings and status rows. Wrap the status row on narrow windows. |
| File dialogs and drag and drop | FilePicker, DirectoryPicker, PathPicker.Choose and AcceptWindowDrops | Retain current dialog defaults, selection handlers and window-wide drop acceptance. |
| Live preview and warning review | TextField.Bind, TextFunc, Observe, ShowDialog, Scroll | Use existing values and filename rules. Display existing diagnostics in a scrollable dialog. |
| Progress without overlapping text | ProgressBarWithLabel(value, false), TextFunc | Put percentage text to the right of the chips. Only the exact bar geometry and colors need styling support. |
| Minimum size and appearance | NewDesktop supports minimum size. AppearanceOptions supports accent, mode and density. AppearanceSnapshot exposes high contrast and reduced motion. | Measure the minimum usable layout. Apply the measured limits with WindowBuilder.MinSize even when a picker has already initialized the host. |

The existing Wizard in settings.go owns navigation and supplies Back, Next or Finish, and Cancel. Its fixed actions do not cover the converter's asynchronous checks, confirmation and automatic advance. Expose a standalone step indicator so any app can keep its own navigation. A new wizard engine, footer widget, summary card widget and verification workflow are unnecessary.


## Phase 1 — Dependency upgrade, window sizing and appearance

Select compatible GoGPU, GoGPU/UI and gg releases for the required capabilities. Review Go version requirements, API changes and the existing [Windows close-veto patch](backend-capabilities.md). Verify close cancellation and normal shutdown against the upgraded backend before changing the patch. Record the selected versions and run existing builds and tests before styling work.

Add `WindowBuilder.MinSize(width, height)`. Apply `Config.WithMinSize` during host creation and `App.SetMinSize` when a picker already created the host. Leave existing limits intact when the builder option is unset. Verify both initialization paths and preserve `NewDesktop` behavior.

Extend AppearanceOptions with optional semantic style overrides resolved once into the existing appearance system. Expose paired foreground and background colors for action states, status tones, tinted surfaces, focus and field borders. Include control metrics, typography and progress geometry. Keep the design's hex values in an application theme. Preserve system high contrast and reduced motion.

Use installed system fonts through existing GoYUI and backend support. On Windows, retain the existing Segoe UI Variable and Segoe UI lookup. Fall back to the backend default when unavailable. Apply regular and bold consistently across labels, controls and headers. Verify measurement and rendering with the same face and size. The converter never measures glyphs or paints text.

Use `#6B7280` for muted text on white and `#526174` for helper text on the tinted drop area. Darken disabled labels on `#F9FAFB` to target 4.5:1 contrast where practical. Verify contrast on the rendered surfaces. Resolve equivalent dark roles and prioritize system high contrast and reduced motion.

## Phase 2 — Buttons and icons

Extend ButtonBuilder in buttons.go with an optional image, icon placement (leading or above), size, gap and a typed style. Reuse Primary, Secondary, disabled bindings, focus behavior and OnClick. Share a monochrome alpha-mask icon renderer with standalone icons. Use the resolved foreground color, preserve transparency and cache scaled images per size and DPI. Keep full-color images available without tint.

| Style supplied by the app | Height | Icon | Label |
|---|---|---|---|
| Footer | 72 | 28 above | 15 bold, baseline 16 from bottom |
| Inline | 48 | 22 leading | 10 gap, vertically centered |
| Drop illustration | Standalone | 64 | Decorative when the text already names the action |

Implement hover, pressed, disabled and a 2 px focus ring with 2 px clearance in the shared painter. Keep one focus target for icon and label. Provide accessible names and tooltips for icon-only controls. Account for the icon, gap and measured label width when sizing buttons. Reuse upstream SVG rendering where suitable. Keep existing keyboard handling unchanged.

The six icons remain converter assets. The application chooses the primary action and supplies callbacks.

## Phase 3 — Reusable presentation components

| Proposed capability | Contract and reuse |
|---|---|
| Stepper | Read-only labels and current index. Render completed checkmarks, current number and upcoming outlines. Use 24 px circles and 3 px connectors. Measure all labels before allocating connector space, keep lines clear of labels and use a stacked layout at narrow widths. Announce current step and total. No routing or validation. |
| StatusChip | Neutral, success, warning and error tones. Bind text and tone. Use a 28 px pill with 13 px regular text. An optional action adds button semantics and keyboard focus. Passive chips stay out of Tab order. Existing Chip is selectable and Badge is numeric. |
| Text overflow and tooltip | Add measured middle ellipsis, full-text tooltip on truncation and an optional activation callback. Keep the full accessible value. Preserve the final filename where possible. Reuse for paths, IDs and table cells. |
| Box border | Add dashed stroke, width and color to BoxStyle. Compose the drop area with a tinted Box, icon, text and Browse button. Keep file access in the existing picker. |
| TextField | Add a trailing hint outside editable text and expose label and field styles. Place the hint beside the editable region inside one visual container. Preserve caret, selection and scrolling geometry. Use 40 px input height, radius 8 and 14 px bold labels. Empty optional values stay empty. |
| ProgressBar | Allow a style override for height, radius and track color. The baseline Windows 11 painter forces 4 px height and radius 2. Support 8 px and radius 4 while retaining the existing label switch. |

## Phase 4 — Read-only verification rows

Compose the three-row preview with existing containers and StatusChip. Build the full list with the upstream virtualized list’s item builder. Share column widths and alignment across headers, preview and full rows. Render only visible rows, preserve keyboard navigation and expose full accessible cell text. Reuse StatusChip for status. Keep Show all, the preview limit and file-specific columns in the converter.

## Phase 5 — Showcase and validation

- Demonstrate generic controls in the GoYUI showcase with long paths, missing values, passive and actionable chips, all button states and progress updates.
- Check responsive step layout, minimum size with and without early picker initialization, and scaling at 100%, 125%, 150%, 175% and 200%.
- Verify light, dark and high-contrast modes, reduced motion, font fallback, keyboard-only navigation and unchanged modal and Enter behavior.
- Run existing builds and tests, check compatibility with unstyled applications and update README.md for the new APIs.

## Phase 6 — Converter integration and acceptance

Adopt the validated GoYUI revision in the converter. Remove its local icon painter and direct GoGPU widget imports. Keep UI code focused on composition, bindings, assets and handlers.

- Keep `MediaPlan` in the converter. Expose a read-only row accessor over its private references with source, effective output and status. Verified rows use the resolved target. The first failed row is missing. Unvisited rows are unchecked. Compute previews with the existing filename rules and pinned selections. Never stat files or generate XML from a render callback.
- The current worker temporarily replaces the view. To show live progress, use `App.Post` to send immutable progress snapshots to the UI thread during the existing check. Do not read mutable worker state while rendering. Keep the first-miss pause, continuation, confirmation and automatic transition. The mockup's 100% Media view can be transient or visible after Back. Do not add a wait at 100%.
- Keep the existing Next and Check files actions. Next is the primary action on steps 1–3, disabled until allowed. Write FCPXML is primary on step 4. After success keep the single centered Exit action. Place Write FCPXML in the right footer slot.
- Treat the red numbered callouts and component gallery as design annotations. The example suffix and extension are illustrative. With both entered, the live preview must show test_enhanced.mov. Do not prefill values or change conversion defaults.

Compare Project and Media with the mockup, then verify Output, Export and completion. Confirm the footer stays fixed, Export remains visible, and the same project produces the same file references and warning decisions.
