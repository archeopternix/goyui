package yui

import "github.com/gogpu/ui/widget"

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
