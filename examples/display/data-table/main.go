package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Data Table", 480, 360, 320, 240)
	cols := []yui.TableColumn{{ID: "name", Title: "Name", Width: 200}, {ID: "qty", Title: "Qty", Width: 80}}
	rows := [][2]string{{"Apple", "3"}, {"Pear", "5"}}
	count := yui.NewValue(len(rows))
	sel := yui.NewValue(-1)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.DataTable("Stock", cols, count.AsReadonly(), sel, func(r int, col string) string { if col == "name" { return rows[r][0] }; return rows[r][1] }, func(r int) { log.Println(r) }, nil),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
