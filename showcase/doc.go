// Package showcase owns the GoYUI Studio window, demos, and embedded assets.
// The examples/showcase command calls [Run] on the main goroutine. Run scopes
// demo work to the window and releases the owned fixtures on exit.
//
// The navigation tree, preview, source view, and metadata browser share the
// active demo. Source assets and artwork are embedded with the package. Go
// source and documentation are available in the native build. Catalog coverage
// derives from the registered descriptors and demo declarations. The Business
// and Media catalogs are browsable independently of core demo coverage.
//
// Demo values persist across a theme remount. The event monitor retains up to
// 1,000 records and refreshes at most ten times per second. The job example
// processes 50 synthetic items by default at 60 ms each and can inject a failure
// at item 20. The file browser previews embedded fixtures and leaves external
// file operations to explicit user actions.
package showcase
