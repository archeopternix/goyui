package yui

import (
	"slices"

	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/gridview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// TableColumn describes a table column and whether users can sort by it.
type TableColumn struct {
	ID, Title string
	Width     int
	Sortable  bool
}

// DataTable displays virtual rows. Cells are resolved by row and column ID.
func DataTable(label string, columns []TableColumn, count state.ReadonlySignal[int], selected Value[int], cell func(int, string) string, onSelect func(int), onSort func(string, bool)) Component {
	return dataTable(label, columns, count, selected, cell, onSelect, onSort, ViewSelection[int]{})
}

// DataTableWithSelection highlights a set of rows and reports selection gestures.
func DataTableWithSelection(label string, columns []TableColumn, count ReadonlyValue[int], cursor Value[int], cell func(int, string) string,
	selection ViewSelection[int], onSort func(string, bool)) Component {
	return dataTable(label, columns, count, cursor, cell, nil, onSort, selection)
}

func dataTable(label string, columns []TableColumn, count ReadonlyValue[int], selected Value[int], cell func(int, string) string,
	onSelect func(int), onSort func(string, bool), selection ViewSelection[int]) Component {
	cols := make([]datatable.Column, len(columns))
	for i, c := range columns {
		cols[i] = datatable.Column{Key: c.ID, Title: c.Title, Width: float32(c.Width), Sortable: c.Sortable}
	}
	return nativeFactory(func(p painters) widget.Widget {
		var painter datatable.Painter = material3.DataTablePainter{Theme: p.material}
		var input *selectionInput[int]
		cursor := selected
		if selection.Contains != nil && selection.Choose != nil {
			input = &selectionInput[int]{Value: selected, options: selection, empty: -1}
			cursor = input
			painter = tableSelectionPainter{painter, selection.Contains}
		}
		rows := &tableRowPainter{Painter: painter}
		table := datatable.New(datatable.Columns(slices.Clone(cols)), datatable.RowCountReadonlySignal(count), datatable.CellValue(cell),
			datatable.SelectionModeOpt(datatable.SelectionSingle), datatable.SelectedRowSignal(cursor),
			datatable.OnRowSelect(onSelect), datatable.OnSort(onSort), datatable.A11yLabel(label),
			datatable.PainterOpt(rows))
		if children := table.Children(); len(children) > 0 {
			rows.scroll, _ = children[0].(interface{ ScrollbarInset() float32 })
		}
		if input == nil {
			return table
		}
		return &selectionTable{Widget: table, input: input}
	})
}

type tableRowPainter struct {
	datatable.Painter
	scroll interface{ ScrollbarInset() float32 }
}

func (p *tableRowPainter) PaintRow(canvas widget.Canvas, row datatable.RowPaintState) {
	if p.scroll != nil {
		row.Bounds.Max.X = max(row.Bounds.Min.X, row.Bounds.Max.X-p.scroll.ScrollbarInset())
	}
	p.Painter.PaintRow(canvas, row)
}

type selectionTable struct {
	*datatable.Widget
	input *selectionInput[int]
}

func (t *selectionTable) Event(ctx widget.Context, e event.Event) bool {
	return t.input.handle(ctx, e, t, t.Widget, func() { t.SetNeedsRedraw(true) })
}

// GridView displays a virtual grid and builds cells only as needed.
func GridView(label string, rows state.ReadonlySignal[[]string], selected Value[int], onSelect func(int)) Component {
	return gridView(label, rows, selected, onSelect, ViewSelection[int]{})
}

// GridViewWithSelection highlights a set of cells and reports selection gestures.
func GridViewWithSelection(label string, rows ReadonlyValue[[]string], cursor Value[int], selection ViewSelection[int]) Component {
	return gridView(label, rows, cursor, nil, selection)
}

func gridView(label string, rows ReadonlyValue[[]string], selected Value[int], onSelect func(int), selection ViewSelection[int]) Component {
	return nativeFactory(func(p painters) widget.Widget {
		var painter gridview.Painter = material3.GridViewPainter{Theme: p.material}
		var input *selectionInput[int]
		cursor := selected
		if selection.Contains != nil && selection.Choose != nil {
			input = &selectionInput[int]{Value: selected, options: selection, empty: -1}
			cursor = input
			painter = gridSelectionPainter{painter, selection.Contains, p.palette.Colors.Primary}
		}
		grid := gridview.New(gridview.ItemCountReadonlySignal(mappedSignal[[]string, int]{rows, func(s []string) int { return len(s) }}),
			gridview.ColumnsAuto(true), gridview.ItemSize(150, 54), gridview.Gap(8), gridview.A11yLabel(label),
			gridview.SelectionModeOpt(gridview.SelectionSingle), gridview.SelectedIndexSignal(cursor), gridview.OnSelectionChange(onSelect),
			gridview.BuildCell(func(index int, _ gridview.CellContext) widget.Widget {
				records := rows.Get()
				if index < 0 || index >= len(records) {
					return primitives.Text("")
				}
				return primitives.Box(primitives.Text(records[index])).Padding(8)
			}), gridview.PainterOpt(painter))
		return &liveGrid{Widget: grid, rows: rows, input: input}
	})
}

type liveGrid struct {
	*gridview.Widget
	rows  state.ReadonlySignal[[]string]
	input *selectionInput[int]
}

func (g *liveGrid) Event(ctx widget.Context, e event.Event) bool {
	if g.input == nil {
		return g.Widget.Event(ctx, e)
	}
	return g.input.handle(ctx, e, g, g.Widget, g.InvalidateData)
}

func (g *liveGrid) Mount(ctx widget.Context) {
	g.Widget.Mount(ctx)
	stop := g.rows.SubscribeForever(func(_ []string) { g.InvalidateData(); g.MarkNeedsLayout(); ctx.Invalidate() })
	g.AddBinding(unsubscribeBinding(stop))
}

// GridCells displays a fixed number of virtual cells built from components.
func GridCells(label string, count, width, height int, selected Value[int], cell func(int) Component, onSelect func(int)) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return gridview.New(gridview.ItemCount(count), gridview.ItemSize(float32(width), float32(height)),
			gridview.ColumnsAuto(true), gridview.Gap(8), gridview.A11yLabel(label),
			gridview.SelectionModeOpt(gridview.SelectionSingle), gridview.SelectedIndexSignal(selected), gridview.OnSelectionChange(onSelect),
			gridview.BuildCell(func(index int, _ gridview.CellContext) widget.Widget {
				if index < 0 || index >= count || cell == nil {
					return primitives.Text("")
				}
				child, err := buildContent(cell(index), p)
				if err != nil {
					return primitives.Text(err.Error())
				}
				return child
			}), gridview.PainterOpt(material3.GridViewPainter{Theme: p.material}))
	})
}
