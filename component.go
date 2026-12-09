package yui

import (
	"errors"
	"fmt"

	"github.com/gogpu/ui/widget"
)

// Component builds a snapshot of a native widget or composition.
type Component interface {
	Build() (Node, error)
}

// NativeSpec describes the native widget constructed for a node.
type NativeSpec interface {
	nativeWidget(painters, []widget.Widget) widget.Widget
}

// Node is a component snapshot. Nonempty IDs must be unique within a window.
type Node struct {
	ID       string
	Spec     NativeSpec
	Children []Node
}

// Native adapts a factory that returns a fresh, non-nil GoGPU widget per mount.
type Native func() widget.Widget

// NativeWithAppearance adapts a native widget factory that reads the window's
// appearance at layout and paint time.
func NativeWithAppearance(factory func(AppearanceContext) widget.Widget) Component {
	if factory == nil {
		return Native(nil)
	}
	return nativeFactory(func(p painters) widget.Widget { return factory(AppearanceContext{style: p}) })
}

// WrapNative decorates the native widget built for content, using the active
// design system. The wrapper owns the resulting widget's lifecycle.
func WrapNative(content Component, wrap func(widget.Widget) widget.Widget) Component {
	return composition{[]Component{content}, func(_ painters, children []widget.Widget) widget.Widget {
		return wrap(children[0])
	}}
}

// Build snapshots the native widget factory.
func (f Native) Build() (Node, error) {
	if f == nil {
		return Node{}, errors.New("nil native widget factory")
	}
	return Node{Spec: nativeFactory(func(painters) widget.Widget { return f() })}, nil
}

type nativeFactory func(painters) widget.Widget

func (f nativeFactory) nativeWidget(p painters, _ []widget.Widget) widget.Widget { return f(p) }

type containerFactory func(painters, []widget.Widget) widget.Widget

func (f containerFactory) nativeWidget(p painters, children []widget.Widget) widget.Widget {
	return f(p, children)
}

type composition struct {
	children []Component
	factory  containerFactory
}

func (c composition) Build() (Node, error) {
	node, err := Column().Children(c.children...).Build()
	node.Spec = c.factory
	return node, err
}

func buildContent(component Component, p painters) (widget.Widget, error) {
	if component == nil {
		return nil, errors.New("nil component")
	}
	n, err := component.Build()
	if err != nil {
		return nil, err
	}
	if err := n.validate(make(map[*Node]bool), make(map[string]bool)); err != nil {
		return nil, err
	}
	return n.native(p)
}

// Native builds a fresh widget tree using the given design system.
func (n Node) Native(design Theme) (widget.Widget, error) {
	if err := n.validate(make(map[*Node]bool), make(map[string]bool)); err != nil {
		return nil, err
	}
	_, p, err := design.resolve()
	if err != nil {
		return nil, err
	}
	return n.native(p)
}

func (n *Node) validate(path map[*Node]bool, ids map[string]bool) error {
	if path[n] {
		return errors.New("component tree contains a cycle")
	}
	if n.Spec == nil {
		return errors.New("component has no native spec")
	}
	if n.ID != "" {
		if ids[n.ID] {
			return fmt.Errorf("duplicate component ID %q", n.ID)
		}
		ids[n.ID] = true
	}
	switch n.Spec.(type) {
	case layoutSpec, containerFactory:
	default:
		if len(n.Children) != 0 {
			return errors.New("control cannot contain children")
		}
	}
	path[n] = true
	defer delete(path, n)
	for i := range n.Children {
		if err := n.Children[i].validate(path, ids); err != nil {
			return fmt.Errorf("child %d: %w", i+1, err)
		}
	}
	return nil
}

func (n Node) native(p painters) (widget.Widget, error) {
	children := make([]widget.Widget, len(n.Children))
	for i, child := range n.Children {
		built, err := child.native(p)
		if err != nil {
			return nil, fmt.Errorf("child %d: %w", i+1, err)
		}
		children[i] = built
	}
	w := n.Spec.nativeWidget(p, children)
	if w == nil {
		return nil, errors.New("native widget factory returned nil")
	}
	return w, nil
}
