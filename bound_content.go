package yui

import (
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// changingContent replaces one owned subtree at a time for structural updates.
func changingContent[T any](value state.ReadonlySignal[T], build func(T) Component) Component {
	return nativeFactory(func(p painters) widget.Widget {
		makeChild := func(value T) widget.Widget {
			child, err := buildContent(build(value), p)
			if err != nil {
				return buildError(err, p)
			}
			return child
		}
		return &mountedPane{Pane: Slot(makeChild(value.Get())), watch: func(pane *Pane, _ widget.Context) widget.Unbinder {
			return unsubscribeBinding(value.SubscribeForever(func(next T) { pane.Replace(makeChild(next)) }))
		}}
	})
}

type mountedPane struct {
	*Pane
	watch func(*Pane, widget.Context) widget.Unbinder
}

func (p *mountedPane) Mount(ctx widget.Context) {
	p.Pane.Mount(ctx)
	if stop := p.watch(p.Pane, ctx); stop != nil {
		p.AddBinding(stop)
	}
}

func buildError(err error, p painters) widget.Widget {
	child, _ := buildContent(Text(err.Error()), p)
	return child
}
