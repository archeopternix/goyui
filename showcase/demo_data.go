package showcase

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	yui "github.com/archeopternix/goyui"
)

const dataRows = 10_000

type dataDemo struct {
	studio                   *studio
	query, selection, detail yui.Value[string]
	index, tab, count        yui.Value[int]
	names                    yui.Value[[]string]
	hierarchy                yui.Value[yui.TreeNode]
	treeSelection            yui.Value[string]
	rows                     []int
	sortColumn               string
	ascending                bool
	region                   *yui.Region
}

func newDataDemo(s *studio) *dataDemo {
	d := &dataDemo{studio: s, query: yui.NewValue(""), selection: yui.NewValue(""), detail: yui.NewValue("No product selected."),
		index: yui.NewValue(-1), tab: yui.NewValue(0), count: yui.NewValue(0), names: yui.NewValue[[]string](nil),
		hierarchy: yui.NewValue(yui.TreeNode{}), treeSelection: yui.NewValue(""), ascending: true}
	d.refresh()
	return d
}

func productName(id int) string { return fmt.Sprintf("Product %05d", id) }

func (d *dataDemo) refresh() {
	query := strings.ToLower(strings.TrimSpace(d.query.Get()))
	d.rows = d.rows[:0]
	for id := 1; id <= dataRows; id++ {
		if query == "" || strings.Contains(strings.ToLower(productName(id)), query) {
			d.rows = append(d.rows, id)
		}
	}
	if d.sortColumn == "stock" {
		slices.SortFunc(d.rows, func(a, b int) int {
			if stock := a%97 - b%97; stock != 0 {
				return stock
			}
			return a - b
		})
	}
	if !d.ascending {
		slices.Reverse(d.rows)
	}
	names := make([]string, len(d.rows))
	root := yui.TreeNode{ID: "products", Label: "Products", Expanded: true}
	row := -1
	for i, id := range d.rows {
		names[i] = productName(id)
		key := strconv.Itoa(id)
		if key == d.selection.Get() {
			row = i
		}
		if i%100 == 0 {
			root.Children = append(root.Children, yui.TreeNode{ID: fmt.Sprintf("group-%d", i), Label: fmt.Sprintf("Rows %d–%d", i+1, min(i+100, len(d.rows))), Expanded: i == 0})
		}
		group := &root.Children[len(root.Children)-1]
		group.Children = append(group.Children, yui.TreeNode{ID: key, Label: names[i]})
	}
	d.names.Set(names)
	d.hierarchy.Set(root)
	d.count.Set(len(d.rows))
	d.index.Set(row)
	if row >= 0 {
		d.treeSelection.Set(d.selection.Get())
		id := d.rows[row]
		d.detail.Set(fmt.Sprintf("%s · stock %d", productName(id), id%97))
	} else {
		d.treeSelection.Set("")
		d.detail.Set("No visible product selected.")
	}
	if d.region != nil {
		d.studio.replace(d.region, d.views())
	}
}

func (d *dataDemo) selectIndex(index int) {
	if index < 0 || index >= len(d.rows) {
		return
	}
	d.selectID(strconv.Itoa(d.rows[index]))
}

func (d *dataDemo) selectID(value string) {
	id, err := strconv.Atoi(value)
	if err != nil {
		d.treeSelection.Set(d.selection.Get())
		return
	}
	index := slices.Index(d.rows, id)
	if index < 0 {
		return
	}
	d.index.Set(index)
	d.selection.Set(value)
	d.treeSelection.Set(value)
	d.detail.Set(fmt.Sprintf("%s · stock %d", productName(id), id%97))
	d.studio.note("data.selection", "select", productName(id))
}

func (d *dataDemo) activate() {
	if index := d.index.Get(); index >= 0 && index < len(d.rows) {
		name := productName(d.rows[index])
		d.detail.Set("Activated " + name)
		d.studio.note("data.selection", "activate", name)
	}
}

func (d *dataDemo) reset() {
	d.query.Set("")
	d.selection.Set("")
	d.detail.Set("No product selected.")
	d.sortColumn = ""
	d.ascending = true
	d.tab.Set(0)
	d.refresh()
}

func (d *dataDemo) views() yui.Component {
	if len(d.rows) == 0 {
		return yui.Text("No matching products.")
	}
	table := yui.DataTable("Products", []yui.TableColumn{
		{ID: "name", Title: "Product", Width: 230, Sortable: true}, {ID: "stock", Title: "Stock", Sortable: true},
	}, d.count, d.index, func(row int, column string) string {
		if row < 0 || row >= len(d.rows) {
			return ""
		}
		id := d.rows[row]
		if column == "stock" {
			return strconv.Itoa(id % 97)
		}
		return productName(id)
	}, d.selectIndex, func(column string, ascending bool) {
		d.sortColumn, d.ascending = column, ascending
		// Keep the table mounted so its native sort indicator is preserved.
		region := d.region
		d.region = nil
		d.refresh()
		d.region = region
		d.studio.note("data.table", "sort", column)
	})
	return frame(0, 460, d.studio.previewTabs([]yui.Tab{
		{Label: "List", Content: yui.List(d.names, d.index, 30, d.selectIndex)},
		{Label: "Grid", Content: yui.GridView("Product cards", d.names, d.index, d.selectIndex)},
		{Label: "Tree", Content: yui.Tree("Product groups", d.hierarchy, d.treeSelection, d.selectID)},
		{Label: "Table", Content: table},
	}, d.tab, nil))
}

func (d *dataDemo) preview() yui.Component {
	d.region = yui.NewRegion(d.views())
	return yui.Column().Padding(22).Gap(12).Children(heading("Data explorer"),
		d.studio.app.SearchBox(d.studio.ctx, "Filter products", d.query, refreshInterval, func(string) { d.refresh() }),
		yui.TextFunc(func() string { return fmt.Sprintf("%d of %d products", d.count.Get(), dataRows) }, yui.Observe(d.count)),
		d.region, yui.BoundLabel(d.detail), action("Activate selected", d.activate))
}
