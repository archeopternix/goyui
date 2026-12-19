package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Master Detail", 480, 360, 320, 240)
	items := yui.NewValue([]yui.RadioOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
	sel := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.MasterDetail(items.AsReadonly(), sel, func(id string) yui.Component { return yui.Text("Details for " + id) }, func(id string) { log.Println(id) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
