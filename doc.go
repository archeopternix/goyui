// Package yui provides GoYUI's typed desktop UI builders and native runtime.
//
// Build layouts and widgets as [Component] values. [App.SetContent] validates
// and builds a new tree before replacing the current content. Run the window on
// the main goroutine and update the mounted tree and its UI bindings on the UI
// thread. Workers use [App.Post] to queue context-scoped work for the UI thread.
// A queued callback can be discarded if its context is canceled or the app
// exits. [Region] supports replacing a single subtree, and native bindings
// release their subscriptions when widgets unmount.
//
// [Value] represents mutable state, and [ReadonlyValue] exposes observation
// without mutation. Text fields can validate an editable draft independently of
// the application value. [TypedTextField] publishes only valid parsed edits.
//
// [Job] manages one background run at a time. Close guards request cooperative
// cancellation. [LogViewer] reads a bounded preview and pages from the
// file-backed log. The host chooses the output policy and owns its files.
//
// [RegisterBuiltins] adds metadata to a [WidgetRegistry] for catalog and
// documentation consumers. Native Go constructors work without registration.
// Public extension IDs are namespaced. Register the optional widget groups
// through the business and media packages when their descriptors are needed.
// [MarkdownViewer] and [CodeBlock] display documentation and source in native UI.
package yui
