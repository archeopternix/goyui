package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

type item struct {
	ID, Name string
}

func main() {
	app := yui.NewDesktop("Editable Data Table", 480, 360, 320, 240)
	rows := yui.NewValue([]item{{ID: "1", Name: "Anvil"}})
	sel := yui.NewValue(0)
	cols := []business.EditColumn[item]{{TableColumn: yui.TableColumn{ID: "name", Title: "Name", Width: 200}, Format: func(i item) string { return i.Name }, Parse: func(r item, in string) (item, error) { r.Name = in; return r, nil }}}
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.EditableDataTable("Items", cols, rows.AsReadonly(), func(i item) string { return i.ID }, sel, func(id string, u item) error { rows.Set([]item{u}); return nil }, nil),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
