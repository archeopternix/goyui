package business

import yui "github.com/archeopternix/goyui"

// Register adds business widget descriptors to the catalog.
func Register(registry *yui.WidgetRegistry) error { return yui.RegisterBusinessWidgets(registry) }
