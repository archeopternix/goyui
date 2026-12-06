# GoYUI library concept v1.5

## Purpose

GoYUI is a lightweight native desktop UI library inspired by Thinlet. Its primary authoring interface is typed Fluent Go. Applications use ordinary Go functions to compose controls and layouts, bind data, and connect callbacks. Reusable desktop workflows should reduce application code while keeping the core useful for a small form.

## Design requirements

- Support pure Go desktop builds with CGO disabled. A deployed app can be a single executable with embedded assets. Native graphics drivers and operating system services are allowed.
- Use GoGPU for windowing, rendering, input, and native widgets. Reuse backend capabilities and report unsupported behavior clearly. Verify platform behavior in a running application before claiming parity.
- Keep construction, validation, and mounting consistent. Use typed contracts for components, properties, and events. Validation should identify where a configuration failed and preserve the last valid view.
- Support keyboard navigation, focus, accessible labels, resizable layouts, and theme changes wherever the backend supports them.
- Keep the UI responsive while background work runs. Support progress, cancellation, bounded UI updates and logs, and predictable cleanup when a window closes.
- Keep the host in control of business rules, media decoding and output, external services, persistence, and file operations.

## Library scope

| Area | Scope |
|---|---|
| Core | Windows, controls, layouts, rendering, observable values, themes, and lifecycle |
| Desktop workflows | File and directory selection, file drops, dialogs, validation, settings, job controls, progress, and log viewing |
| Business | Typed forms, numeric and date inputs, lookups, editable tables, filtering, pagination, addresses, and Kanban |
| Media | Image viewing, comparison and editing, histograms, timelines, waveforms, and playback controls for host-provided transports |
| Widget extensions | Typed Go composition and an opt-in catalog with stable IDs, examples, properties, events, and capability requirements |

Native applications remain outside the scope of any mandatory registry or document format. The concept does not require migrating dvsplit. A visual designer, arbitrary scripting, browser rendering, and an application workflow engine are outside scope.

## Optional developer tooling

YAML and JSON are optional authoring formats. If offered, they use explicitly registered widgets, values and actions and preserve the same validation rules as native Go. Documents contain serializable data, and application behavior stays in Go. Diagnostics should identify invalid fields and their source locations. Catalog documentation and schemas should use the same metadata.

A widget package manager is an optional developer tool. Dependency selection should be explicit, reviewable, and reproducible. It should validate package metadata and update project configuration atomically. Applications do not need the package manager at runtime.

Dashboard components are optional. Their scope includes KPI cards, common statistical charts, and calendar and schedule views with accessible labels and selection where appropriate.

## Acceptance

- A small app can build, mount, validate, and update a typed UI with CGO disabled.
- A background workflow can select inputs, simulate or start work, report progress, cancel safely, and display bounded logs.
- A host can add a widget and discover its public contract through the catalog.
- Platform verification records build and GUI results separately.
- Studio provides interactable reference examples of the library.

See the [core package documentation](../doc.go), [business package documentation](../business/doc.go), [media package documentation](../media/doc.go), and [backend capability report](backend-capabilities.md).
