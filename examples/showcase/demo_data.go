package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	yui "github.com/archeopternix/goyui"
)

const dataRows = 10_000

type dataDemo struct {
	studio            *studio
	query, detail     yui.Value[string]
	selected          yui.Value[map[int]bool]
	anchor            int
	previousTab       int
	index, tab, count yui.Value[int]
	names             yui.Value[[]string]
	hierarchy         yui.Value[yui.TreeNode]
	treeSelection     yui.Value[string]
	rowIDs            yui.Value[[]int]
	sortColumn        string
	ascending         bool
	region            *yui.Region
}

func newDataDemo(s *studio) *dataDemo {
	d := &dataDemo{studio: s, query: yui.NewValue(""), selected: yui.NewValue(map[int]bool{}), detail: yui.NewValue("No product selected."),
		index: yui.NewValue(-1), tab: yui.NewValue(0), count: yui.NewValue(0), names: yui.NewValue[[]string](nil), rowIDs: yui.NewValue[[]int](nil),
		hierarchy: yui.NewValue(yui.TreeNode{}), treeSelection: yui.NewValue(""), ascending: true}
	d.refresh()
	return d
}

func productName(id int) string { return fmt.Sprintf("Product %05d", id) }

func (d *dataDemo) refresh() {
	query := strings.ToLower(strings.TrimSpace(d.query.Get()))
	focused := d.focusedID()
	var rows []int
	for id := 1; id <= dataRows; id++ {
		if query == "" || strings.Contains(strings.ToLower(productName(id)), query) {
			rows = append(rows, id)
		}
	}
	if d.sortColumn == "stock" {
		slices.SortFunc(rows, func(a, b int) int {
			if stock := a%97 - b%97; stock != 0 {
				return stock
			}
			return a - b
		})
	}
	if !d.ascending {
		slices.Reverse(rows)
	}
	names := make([]string, len(rows))
	root := yui.TreeNode{ID: "products", Label: "Products", Expanded: true}
	row := -1
	for i, id := range rows {
		names[i] = productName(id)
		key := strconv.Itoa(id)
		if id == focused {
			row = i
		}
		if i%100 == 0 {
			root.Children = append(root.Children, yui.TreeNode{ID: fmt.Sprintf("group-%d", i), Label: fmt.Sprintf("Rows %d–%d", i+1, min(i+100, len(rows))), Expanded: i == 0})
		}
		group := &root.Children[len(root.Children)-1]
		group.Children = append(group.Children, yui.TreeNode{ID: key, Label: names[i]})
	}
	d.rowIDs.Set(rows)
	d.names.Set(names)
	d.hierarchy.Set(root)
	d.count.Set(len(rows))
	d.index.Set(row)
	if row >= 0 {
		d.treeSelection.Set(strconv.Itoa(rows[row]))
	} else {
		d.treeSelection.Set("")
	}
	d.selectionDetails()
	if d.region != nil {
		d.studio.replace(d.region, d.views())
	}
}

func (d *dataDemo) focusedID() int {
	rows := d.rowIDs.Get()
	if d.tab.Get() == 2 {
		id, _ := strconv.Atoi(d.treeSelection.Get())
		return id
	}
	if i := d.index.Get(); i >= 0 && i < len(rows) {
		return rows[i]
	}
	return 0
}

func (d *dataDemo) choose(index int, action yui.SelectionAction) {
	rows := d.rowIDs.Get()
	if index < 0 || index >= len(rows) {
		return
	}
	id := rows[index]
	selected := maps.Clone(d.selected.Get())
	switch action {
	case yui.SelectToggle:
		if selected[id] {
			delete(selected, id)
		} else {
			selected[id] = true
		}
		d.anchor = id
	case yui.SelectRange:
		anchor := slices.Index(rows, d.anchor)
		if anchor < 0 {
			anchor = index
			d.anchor = id
		}
		for _, rowID := range rows[min(anchor, index) : max(anchor, index)+1] {
			selected[rowID] = true
		}
	default:
		selected = map[int]bool{id: true}
		d.anchor = id
	}
	d.selected.Set(selected)
	d.index.Set(index)
	d.treeSelection.Set(strconv.Itoa(id))
	d.selectionDetails()
	d.studio.note("data.selection", "select", d.detail.Get())
}

func (d *dataDemo) selectionDetails() {
	rows := d.rowIDs.Get()
	selected := d.selected.Get()
	if len(selected) == 1 {
		for id := range selected {
			if slices.Contains(rows, id) {
				d.detail.Set(fmt.Sprintf("%s · stock %d", productName(id), id%97))
				return
			}
		}
	}
	d.detail.Set(fmt.Sprintf("%d products selected", len(selected)))
}

func (d *dataDemo) activate() {
	rows := d.rowIDs.Get()
	selected := d.selected.Get()
	var count, last int
	for _, id := range rows {
		if selected[id] {
			count++
			last = id
		}
	}
	if count == 0 {
		return
	}
	message := fmt.Sprintf("Activated %d products", count)
	if count == 1 {
		message = "Activated " + productName(last)
	}
	d.detail.Set(message)
	d.studio.note("data.selection", "activate", message)
}

func (d *dataDemo) syncCursor(tab int) {
	rows := d.rowIDs.Get()
	previous := d.previousTab
	d.previousTab = tab
	if tab == 2 {
		if i := d.index.Get(); i >= 0 && i < len(rows) {
			d.treeSelection.Set(strconv.Itoa(rows[i]))
		}
		return
	}
	if id, err := strconv.Atoi(d.treeSelection.Get()); err == nil && id > 0 && previous == 2 {
		d.index.Set(slices.Index(rows, id))
	}
}

func (d *dataDemo) reset() {
	d.query.Set("")
	d.selected.Set(map[int]bool{})
	d.anchor = 0
	d.index.Set(-1)
	d.treeSelection.Set("")
	d.previousTab = 0
	d.sortColumn = ""
	d.ascending = true
	d.tab.Set(0)
	d.refresh()
}

func (d *dataDemo) views() yui.Component {
	if len(d.rowIDs.Get()) == 0 {
		return yui.Text("No matching products.")
	}
	selection := yui.ViewSelection[int]{
		Contains: func(row int) bool {
			rows := d.rowIDs.Get()
			return row >= 0 && row < len(rows) && d.selected.Get()[rows[row]]
		},
		Choose: d.choose,
	}
	treeSelection := yui.ViewSelection[string]{
		Contains: func(key string) bool { id, _ := strconv.Atoi(key); return d.selected.Get()[id] },
		Choose: func(key string, action yui.SelectionAction) {
			id, _ := strconv.Atoi(key)
			d.choose(slices.Index(d.rowIDs.Get(), id), action)
		},
	}
	table := yui.DataTableWithSelection("Products", []yui.TableColumn{
		{ID: "name", Title: "Product", Width: 230, Sortable: true}, {ID: "stock", Title: "Stock", Sortable: true},
	}, d.count, d.index, func(row int, column string) string {
		rows := d.rowIDs.Get()
		if row < 0 || row >= len(rows) {
			return ""
		}
		id := rows[row]
		if column == "stock" {
			return strconv.Itoa(id % 97)
		}
		return productName(id)
	}, selection, func(column string, ascending bool) {
		d.sortColumn, d.ascending = column, ascending
		// Keep the table mounted so its native sort indicator is preserved.
		region := d.region
		d.region = nil
		d.refresh()
		d.region = region
		d.studio.note("data.table", "sort", column)
	})
	return frame(0, 460, d.studio.previewTabs([]yui.Tab{
		{Label: "List", Content: insetList(yui.ListWithSelection(d.names, d.index, 30, selection))},
		{Label: "Grid", Content: yui.GridViewWithSelection("Product cards", d.names, d.index, selection)},
		{Label: "Tree", Content: yui.TreeWithSelection("Product groups", d.hierarchy, d.treeSelection, treeSelection)},
		{Label: "Table", Content: table},
	}, d.tab, d.syncCursor))
}

func (d *dataDemo) preview() yui.Component {
	d.region = yui.NewRegion(d.views())
	return yui.Column().Padding(22).Gap(12).Children(heading("Data explorer"),
		d.studio.app.SearchBox(d.studio.ctx, "Filter products", d.query, refreshInterval, func(string) { d.refresh() }),
		yui.TextFunc(func() string { return fmt.Sprintf("%d of %d products", d.count.Get(), dataRows) }, yui.Observe(d.count)),
		d.region, yui.BoundLabel(d.detail), action("Activate selected", d.activate))
}
