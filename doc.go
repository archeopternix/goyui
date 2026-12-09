// Package yui builds desktop applications with typed Go components, reactive
// bindings, and GoGPU rendering. Import "github.com/archeopternix/goyui" to
// compose layouts, controls, and views with ordinary Go functions.
//
// # Build a window
//
// A [Window] takes [Component] values as children. Nest [Row], [Column], or
// [Grid] to arrange controls, use [Panel] to group related content, and use
// [Expanded] to fill the remaining space. Window dimensions and layout
// spacing use logical pixels.
//
// This program binds a text field and a display label to the same value.
// Typing updates the label, and the Clear button updates both widgets.
//
//	package main
//
//	import (
//		"log"
//
//		yui "github.com/archeopternix/goyui"
//	)
//
//	func main() {
//		name := yui.NewValue("")
//		window := yui.Window("Name").Size(420, 260).Padding(16).Gap(8).
//			Children(
//				yui.TextField("Your name").Bind(name),
//				yui.BoundLabel(name.AsReadonly()),
//				yui.Button("Clear").OnClick(func() { name.Set("") }),
//			)
//		if err := window.Run(); err != nil {
//			log.Fatal(err)
//		}
//	}
//
// # Choose and bind widgets
//
// Use [Button] for actions, [Checkbox] for boolean choices, [Dropdown] or
// [Radio] for selecting an option, and [Slider] for a numeric range. Use
// [TextField] for single-line editing and [TextArea] for multiline editing.
// [IntegerField] and [TypedTextField] keep the editable draft separate from
// the typed application value and publish valid edits.
//
// [NewValue] creates a mutable [Value]. Pass its [ReadonlyValue] view to
// display-only widgets such as [BoundLabel] and [ProgressBar]. For a formatted
// label, use [TextFunc] with [Observe] to specify the values that drive it.
// [ReadOnlyTextArea] displays selectable, copyable multiline text.
//
// Use [List], [GridView], [Tree], and [DataTable] for collections. [Tabs] groups
// views, [Split] creates resizable panes, and [ScrollContent] provides a
// scrollable viewport. [MarkdownViewer] displays formatted documentation, and
// [CodeBlock] displays source. The business and media subpackages add forms,
// typed fields, image tools, and controls for host-provided playback.
//
// # Update a running application
//
// Use [App.RunWindow] when callbacks need an app created with [New]. Run the
// window on the main goroutine and update mounted widgets on the UI thread.
// Workers use [App.Post] to queue UI work with a context. Pending callbacks can
// be discarded on cancellation or shutdown.
//
// [App.SetContent] builds replacement content before swapping the root.
// [Region.Replace] updates one part of the window, and widget subscriptions
// are released on unmount. Set the initial profile with
// [WindowBuilder.Appearance] or update mounted controls with [App.UseAppearance].
//
// [FilePicker] and [DirectoryPicker] bind native selections on Windows and
// macOS. Pair [NewJob] with [JobActions] and [JobProgress] for cancellable
// background work. [Job.CloseGuard] requests cancellation while the worker is
// active, and [LogViewer] displays a preview or a page from a host-owned log.
//
// # Extend the widget catalog
//
// Compose custom components from built-in widgets or use [Native] to adapt a
// GoGPU widget factory. [NativeWithAppearance] supplies semantic colors and
// metrics to appearance-aware extensions. Go constructors work directly.
// Use [RegisterBuiltins] and [WidgetRegistry.RegisterAll] when an application
// needs searchable descriptors for built-in or custom widgets. Give external
// descriptors namespaced IDs.
package yui
