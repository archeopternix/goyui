package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Grid View", 480, 360, 320, 240)
	items := yui.NewValue([]string{"A", "B", "C"})
	sel := yui.NewValue(-1)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.GridView("Items", items.AsReadonly(), sel, func(i int) { log.Println(i) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
