package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Multi Select", 480, 360, 320, 240)
	sel := yui.NewValue([]string{"a"})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.MultiSelect("Tags", []yui.RadioOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, sel, func(ids []string) { log.Println(ids) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
