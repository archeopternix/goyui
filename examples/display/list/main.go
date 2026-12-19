package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("List", 480, 360, 320, 240)
	rows := yui.NewValue([]string{"one", "two", "three"})
	sel := yui.NewValue(-1)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.List(rows.AsReadonly(), sel, 24, func(i int) { log.Println(i) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
