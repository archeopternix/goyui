package media

import yui "github.com/archeopternix/goyui"

// Register adds media widget descriptors to the catalog.
func Register(registry *yui.WidgetRegistry) error { return yui.RegisterMediaWidgets(registry) }
