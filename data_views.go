package yui

import (
	"slices"

	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/gridview"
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
	cols := make([]datatable.Column, len(columns))
	for i, c := range columns {
		cols[i] = datatable.Column{Key: c.ID, Title: c.Title, Width: float32(c.Width), Sortable: c.Sortable}
	}
	return nativeFactory(func(p painters) widget.Widget {
		return datatable.New(datatable.Columns(slices.Clone(cols)), datatable.RowCountReadonlySignal(count), datatable.CellValue(cell),
			datatable.SelectionModeOpt(datatable.SelectionSingle), datatable.SelectedRowSignal(selected),
			datatable.OnRowSelect(onSelect), datatable.OnSort(onSort), datatable.A11yLabel(label),
			datatable.PainterOpt(material3.DataTablePainter{Theme: p.material}))
	})
}

// GridView displays a virtual grid and builds cells only as needed.
func GridView(label string, rows state.ReadonlySignal[[]string], selected Value[int], onSelect func(int)) Component {
	return nativeFactory(func(p painters) widget.Widget {
		grid := gridview.New(gridview.ItemCountReadonlySignal(mappedSignal[[]string, int]{rows, func(s []string) int { return len(s) }}),
			gridview.ColumnsAuto(true), gridview.ItemSize(150, 54), gridview.Gap(8), gridview.A11yLabel(label),
			gridview.SelectionModeOpt(gridview.SelectionSingle), gridview.SelectedIndexSignal(selected), gridview.OnSelectionChange(onSelect),
			gridview.BuildCell(func(index int, _ gridview.CellContext) widget.Widget {
				records := rows.Get()
				if index < 0 || index >= len(records) {
					return primitives.Text("")
				}
				return primitives.Box(primitives.Text(records[index])).Padding(8)
			}), gridview.PainterOpt(material3.GridViewPainter{Theme: p.material}))
		return &liveGrid{Widget: grid, rows: rows}
	})
}

type liveGrid struct {
	*gridview.Widget
	rows state.ReadonlySignal[[]string]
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
