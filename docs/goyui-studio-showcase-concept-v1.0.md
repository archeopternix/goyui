# GoYUI Studio concept v1.0

## Purpose

Studio is a native reference application for exploring the GoYUI widget catalog. It demonstrates real interactions with the public GoYUI API and provides Go source and API documentation for the active demo.

## User experience

- Provide searchable navigation, a preview, Go source, documentation, a property inspector, and an event monitor. Make the panes resizable and keep the inspector reachable on narrow windows.
- Support keyboard navigation, visible focus, and accessible labels. Preserve active demo values and selection when switching themes. Reset restores the active demo's defaults.
- Display coverage from the registered widgets and actual demonstrations. Report unsupported interactions and platform capabilities accurately.
- Show a bounded event history with pause, filtering, and copy. Keep secrets and full file paths out of recorded events.
- Offer declarative previews and schema export if the optional tooling is available.

## Demonstrations and acceptance

| Page | What users can do |
|---|---|
| Overview | Browse registered widgets and filter the catalog by category |
| Input controls | Edit, submit, and validate inputs, change selections, and reset values |
| Layout playground | Adjust spacing, alignment, wrapping, and sizing, then resize and scroll the preview |
| Data explorer | Search, sort, select, and activate items in virtualized views with a shared selection ID |
| Navigation | Switch tabs, resize panes, run commands, and dock or undock a panel |
| Dialogs and feedback | Open and dismiss dialogs and popovers, respond to a confirmation, and interact with notifications and toasts |
| Charts and progress | Start, pause, and reset a bounded data feed and view progress |
| File explorer | Browse embedded fixtures, select or drop input files, and choose an output directory |
| Background jobs | Simulate, start, cancel, and retry a mock job, inspect logs, and exercise the close guard |
| Forms and settings | Apply or reset validated settings and complete a wizard |
| Graphics and rendering | Animate, pause, and resize a GPU preview, and compare cached and uncached drawing |
| Widget registry | Search real descriptors and read examples, bindings, events, and platform constraints |

Demos use synthetic job data and embedded fixtures. External paths require an explicit user choice. Studio preserves standard window decorations. A custom title bar belongs in an isolated secondary demo window if supported.

See the [Studio command documentation](../examples/showcase/doc.go) and [build and verification notes](../examples/showcase/README.md).
