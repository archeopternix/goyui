package yui

import (
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/docking"
	"github.com/gogpu/ui/core/gridview"
	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/theme/devtools"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// viewPainters holds the GoGPU painters selected for one appearance snapshot.
type viewPainters struct {
	linechart   linechart.Painter
	treeview    treeview.Painter
	listview    listview.Painter
	gridview    gridview.Painter
	datatable   datatable.Painter
	splitview   splitview.Painter
	popover     popover.Painter
	collapsible collapsible.Painter
	docking     docking.Painter
	menu        menu.Painter
}

func (p *resolvedAppearance) setViewPainters() {
	p.linechart = material3.LineChartPainter{Theme: p.material}
	p.treeview = material3.TreeViewPainter{Theme: p.material}
	p.listview = material3.ListViewPainter{Theme: p.material}
	p.gridview = material3.GridViewPainter{Theme: p.material}
	p.datatable = material3.DataTablePainter{Theme: p.material}
	p.splitview = material3.SplitViewPainter{Theme: p.material}
	p.popover = material3.PopoverPainter{Theme: p.material}
	p.collapsible = material3.CollapsiblePainter{Theme: p.material}
	p.docking = material3.DockingPainter{Theme: p.material}
	p.menu = material3.MenuPainter{Theme: p.material}
	if p.devtools != nil {
		p.linechart = devtools.LineChartPainter{Theme: p.devtools}
		p.treeview = devtools.TreeViewPainter{Theme: p.devtools}
		p.listview = devtools.ListViewPainter{Theme: p.devtools}
		p.datatable = devtools.DataTablePainter{Theme: p.devtools}
		p.splitview = devtools.SplitViewPainter{Theme: p.devtools}
		p.popover = devtools.PopoverPainter{Theme: p.devtools}
		p.collapsible = devtools.CollapsiblePainter{Theme: p.devtools}
		p.docking = devtools.DockingPainter{Theme: p.devtools}
		p.menu = devtools.MenuPainter{Theme: p.devtools}
	}
}

type themedLineChart struct{ painters }

func (p themedLineChart) PaintChart(canvas widget.Canvas, state linechart.PaintState) {
	style := p.current()
	state.Background, state.GridColor = style.tokens.Surface, style.tokens.Outline
	style.linechart.PaintChart(canvas, state)
}

type themedTree struct{ painters }

func (p themedTree) PaintRowBackground(canvas widget.Canvas, state treeview.RowPaintState) {
	p.current().treeview.PaintRowBackground(canvas, state)
}

func (p themedTree) PaintSelection(canvas widget.Canvas, state treeview.RowPaintState) {
	p.current().treeview.PaintSelection(canvas, state)
}

func (p themedTree) PaintExpandIcon(canvas widget.Canvas, state treeview.ExpandIconState) {
	p.current().treeview.PaintExpandIcon(canvas, state)
}

func (p themedTree) PaintConnectorLines(canvas widget.Canvas, state treeview.ConnectorState) {
	p.current().treeview.PaintConnectorLines(canvas, state)
}

func (p themedTree) PaintLabel(canvas widget.Canvas, state treeview.LabelState) {
	p.current().treeview.PaintLabel(canvas, state)
}

func (p themedTree) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	p.current().treeview.PaintEmptyState(canvas, bounds)
}

type themedList struct{ painters }

func (p themedList) PaintDivider(canvas widget.Canvas, state listview.DividerState) {
	p.current().listview.PaintDivider(canvas, state)
}

func (p themedList) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	p.current().listview.PaintEmptyState(canvas, bounds)
}

func (p themedList) PaintItemBackground(canvas widget.Canvas, state listview.ItemPaintState) {
	p.current().listview.PaintItemBackground(canvas, state)
}

func (p themedList) PaintSelection(canvas widget.Canvas, state listview.ItemPaintState) {
	p.current().listview.PaintSelection(canvas, state)
}

type themedGrid struct{ painters }

func (p themedGrid) PaintCellBackground(canvas widget.Canvas, state gridview.CellPaintState) {
	style := p.current()
	if style.tokens.Profile != Material {
		state.ColorScheme = gridColors(style.tokens)
		gridview.DefaultPainter{}.PaintCellBackground(canvas, state)
		return
	}
	style.gridview.PaintCellBackground(canvas, state)
}

func (p themedGrid) PaintSelection(canvas widget.Canvas, state gridview.CellPaintState) {
	style := p.current()
	if style.tokens.Profile != Material {
		state.ColorScheme = gridColors(style.tokens)
		gridview.DefaultPainter{}.PaintSelection(canvas, state)
		return
	}
	style.gridview.PaintSelection(canvas, state)
}

func (p themedGrid) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	style := p.current()
	if style.tokens.Profile != Material {
		canvas.DrawText("No items", bounds, style.tokens.BodySize, style.tokens.MutedText, false, widget.TextAlignCenter)
		return
	}
	style.gridview.PaintEmptyState(canvas, bounds)
}

func gridColors(style AppearanceSnapshot) gridview.GridColorScheme {
	return gridview.GridColorScheme{SelectionColor: style.Selection, HoverColor: style.Surface.Lerp(style.Text, .1),
		FocusColor: style.FocusRing, EmptyTextColor: style.MutedText, CellBackground: style.Surface}
}

type themedTable struct{ painters }

func (p themedTable) PaintHeader(canvas widget.Canvas, bounds geometry.Rect, state datatable.HeaderPaintState) {
	p.current().datatable.PaintHeader(canvas, bounds, state)
}

func (p themedTable) PaintHeaderCell(canvas widget.Canvas, bounds geometry.Rect, state datatable.HeaderCellPaintState) {
	p.current().datatable.PaintHeaderCell(canvas, bounds, state)
}

func (p themedTable) PaintRow(canvas widget.Canvas, state datatable.RowPaintState) {
	p.current().datatable.PaintRow(canvas, state)
}

func (p themedTable) PaintCell(canvas widget.Canvas, state datatable.CellPaintState) {
	p.current().datatable.PaintCell(canvas, state)
}

func (p themedTable) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	p.current().datatable.PaintEmptyState(canvas, bounds)
}

type themedSplit struct{ painters }

func (p themedSplit) PaintDivider(canvas widget.Canvas, state splitview.PaintState) {
	style := p.current()
	if style.tokens.Profile == Windows11 {
		tokens := style.tokens
		state.ColorScheme = splitview.DividerColorScheme{Divider: tokens.Divider, DividerHover: tokens.Outline,
			DividerDrag: tokens.Accent, Handle: tokens.MutedText}
		splitview.DefaultPainter{}.PaintDivider(canvas, state)
		return
	}
	style.splitview.PaintDivider(canvas, state)
}

type themedPopover struct{ painters }

func (p themedPopover) PaintPopover(canvas widget.Canvas, state *popover.PopoverPaintState) {
	p.current().popover.PaintPopover(canvas, state)
}

func (p themedPopover) PaintTooltip(canvas widget.Canvas, state *popover.TooltipPaintState) {
	p.current().popover.PaintTooltip(canvas, state)
}

type themedCollapsible struct{ painters }

func (p themedCollapsible) PaintHeader(canvas widget.Canvas, state collapsible.HeaderState) {
	p.current().collapsible.PaintHeader(canvas, state)
}

type themedDocking struct{ painters }

func (p themedDocking) PaintZoneTabs(canvas widget.Canvas, state docking.ZoneTabsPaintState) {
	p.current().docking.PaintZoneTabs(canvas, state)
}

func (p themedDocking) PaintZoneBorder(canvas widget.Canvas, borderRect geometry.Rect, zone docking.Zone) {
	p.current().docking.PaintZoneBorder(canvas, borderRect, zone)
}

type themedMenu struct{ painters }

func (p themedMenu) PaintMenuBar(canvas widget.Canvas, state *menu.MenuBarPaintState) {
	style := p.current()
	if style.tokens.Profile == Windows11 {
		copy := *state
		copy.ColorScheme = menuColors(style.tokens)
		devtools.MenuPainter{}.PaintMenuBar(canvas, &copy)
		return
	}
	style.menu.PaintMenuBar(canvas, state)
}

func (p themedMenu) PaintMenu(canvas widget.Canvas, state *menu.MenuPaintState) {
	style := p.current()
	if style.tokens.Profile == Windows11 {
		copy := *state
		copy.ColorScheme = menuColors(style.tokens)
		devtools.MenuPainter{}.PaintMenu(canvas, &copy)
		return
	}
	style.menu.PaintMenu(canvas, state)
}

func menuColors(style AppearanceSnapshot) menu.MenuColorScheme {
	hover := style.Surface.Lerp(style.Text, .1)
	return menu.MenuColorScheme{BarBackground: style.Surface, BarText: style.Text, BarHover: hover,
		BarActiveText: style.Text, MenuBackground: style.Surface, MenuBorder: style.Outline, ItemText: style.Text,
		ItemHover: hover, ItemDisabledText: style.MutedText, ShortcutText: style.MutedText,
		SeparatorColor: style.Divider, SubMenuArrow: style.Text}
}
