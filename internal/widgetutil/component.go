package widgetutil

import (
	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/widget"
)

// OnMount binds resources to a component's mounted lifetime.
func OnMount(content yui.Component, mount func(widget.Context) func()) yui.Component {
	return yui.WrapNative(content, func(child widget.Widget) widget.Widget {
		return &mounted{Pane: yui.Slot(child), mount: mount}
	})
}

type mounted struct {
	*yui.Pane
	mount func(widget.Context) func()
}

func (m *mounted) Mount(ctx widget.Context) {
	m.Pane.Mount(ctx)
	if stop := m.mount(ctx); stop != nil {
		m.AddBinding(Unbind(stop))
	}
}

// Unbind adapts a cleanup function to native widget lifecycle management.
type Unbind func()

func (u Unbind) Unbind() { u() }

// Watch runs change on mount and whenever value changes during the mount.
func Watch[T any](content yui.Component, value yui.ReadonlyValue[T], change func(T)) yui.Component {
	return OnMount(content, func(widget.Context) func() {
		change(value.Get())
		return value.SubscribeForever(change)
	})
}

// Dynamic replaces a mounted region when its value changes.
func Dynamic[T any](value yui.ReadonlyValue[T], build func(T) yui.Component) yui.Component {
	region := yui.NewRegion(build(value.Get()))
	return Watch(region, value, func(next T) {
		if err := region.Replace(build(next)); err != nil {
			_ = region.Replace(yui.Text(err.Error()))
		}
	})
}
