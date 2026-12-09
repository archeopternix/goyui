package yui

import (
	"errors"
	"fmt"
	"slices"

	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/layout"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// LayoutBuilder configures a row, column, or grid of components.
type LayoutBuilder struct {
	id       string
	spec     layoutSpec
	children []Component
}

// RowBuilder configures a horizontal layout.
type RowBuilder = LayoutBuilder

// ColumnBuilder configures a vertical layout.
type ColumnBuilder = LayoutBuilder

// GridBuilder configures an equal-width grid.
type GridBuilder = LayoutBuilder

type layoutSpec struct {
	horizontal            bool
	grid                  bool
	columns, padding, gap int
	scroll                bool
	panel                 bool
	paddingSet            bool
	align                 *Alignment
}

// Row creates a horizontal layout.
func Row() *RowBuilder { return &LayoutBuilder{spec: layoutSpec{horizontal: true}} }

// Column creates a vertical layout.
func Column() *ColumnBuilder { return &LayoutBuilder{} }

// Scroll creates a vertically scrollable column.
func Scroll() *ColumnBuilder { return &LayoutBuilder{spec: layoutSpec{scroll: true}} }

// Panel creates a bordered column for related content.
func Panel() *ColumnBuilder { return &LayoutBuilder{spec: layoutSpec{panel: true}} }

// Grid creates a row-major layout with the specified number of equal-width columns.
func Grid(columns int) *GridBuilder {
	return &LayoutBuilder{spec: layoutSpec{grid: true, columns: columns}}
}

// ID sets the layout's unique ID within the window.
func (b *LayoutBuilder) ID(id string) *LayoutBuilder {
	b.id = id
	return b
}

// Children sets the layout's children in order.
func (b *LayoutBuilder) Children(children ...Component) *LayoutBuilder {
	b.children = slices.Clone(children)
	return b
}

// Padding sets the space around the children in logical pixels.
func (b *LayoutBuilder) Padding(pixels int) *LayoutBuilder {
	b.spec.padding = pixels
	b.spec.paddingSet = true
	return b
}

// Gap sets the spacing between children in logical pixels.
func (b *LayoutBuilder) Gap(pixels int) *LayoutBuilder {
	b.spec.gap = pixels
	return b
}

// Align sets how children are placed across the layout's main axis.
func (b *LayoutBuilder) Align(alignment Alignment) *LayoutBuilder {
	b.spec.align = &alignment
	return b
}

// Build snapshots and validates the layout and its descendants.
func (b *LayoutBuilder) Build() (Node, error) {
	node, err := b.build(make(map[*LayoutBuilder]bool))
	if err != nil {
		return Node{}, err
	}
	if err := node.validate(make(map[*Node]bool), make(map[string]bool)); err != nil {
		return Node{}, err
	}
	return node, nil
}

func (b *LayoutBuilder) build(path map[*LayoutBuilder]bool) (Node, error) {
	if b == nil {
		return Node{}, errors.New("nil layout")
	}
	if path[b] {
		return Node{}, errors.New("layout contains itself")
	}
	if b.spec.padding < 0 || b.spec.gap < 0 {
		return Node{}, errors.New("padding and gap must be nonnegative")
	}
	if b.spec.grid && b.spec.columns <= 0 {
		return Node{}, errors.New("grid columns must be positive")
	}
	path[b] = true
	defer delete(path, b)

	node := Node{ID: b.id, Spec: b.spec, Children: make([]Node, 0, len(b.children))}
	for i, child := range b.children {
		if child == nil {
			return Node{}, fmt.Errorf("child %d is nil", i+1)
		}
		var built Node
		var err error
		if nested, ok := child.(*LayoutBuilder); ok {
			built, err = nested.build(path)
		} else {
			built, err = child.Build()
		}
		if err != nil {
			return Node{}, fmt.Errorf("child %d: %w", i+1, err)
		}
		node.Children = append(node.Children, built)
	}
	return node, nil
}

func (s layoutSpec) nativeWidget(p painters, children []widget.Widget) widget.Widget {
	gap, padding := float32(s.gap), float32(s.padding)
	if s.grid {
		tracks := make([]layout.GridTrack, s.columns)
		for i := range tracks {
			tracks[i] = layout.FractionTrack(1)
		}
		grid := layout.GridLayout{Columns: tracks, ColumnGap: gap, RowGap: gap}
		return primitives.VBox(Arrange(&equalGrid{grid}, layout.DefaultStyle(), children...)).
			Padding(padding).CrossAlign(primitives.CrossAxisStretch)
	}
	if s.horizontal {
		row := primitives.HBox(children...).Gap(gap).Padding(padding)
		if s.align != nil {
			row.CrossAlign(s.align.boxAlignment())
		}
		return row
	}
	column := primitives.VBox(children...).Gap(gap).Padding(padding).CrossAlign(primitives.CrossAxisStretch)
	if s.align != nil {
		column.CrossAlign(s.align.boxAlignment())
	}
	if s.scroll {
		return scrollview.New(column, scrollview.PainterOpt(controlPainter{p}))
	}
	if s.panel {
		return newThemedBox(column, p, func(box *primitives.BoxWidget, style AppearanceSnapshot) {
			if !s.paddingSet {
				box.Padding(style.PanelPadding)
			}
			box.Background(style.Surface).BorderStyle(1, style.Outline).Rounded(style.PanelRadius)
		})
	}
	return column
}

type equalGrid struct{ layout.GridLayout }

func (g *equalGrid) Compute(tree layout.LayoutTree, root layout.NodeID, available geometry.Size) layout.Result {
	if available.Width >= geometry.Infinity {
		// Fractional tracks need a finite width even in a scrollable parent.
		var width float32
		for i := range tree.ChildCount(root) {
			child := tree.ChildAt(root, i)
			width = max(width, tree.Measure(child, geometry.Expand()).Width)
		}
		available.Width = float32(len(g.Columns))*width + float32(len(g.Columns)-1)*g.ColumnGap
	}
	return g.GridLayout.Compute(tree, root, available)
}
