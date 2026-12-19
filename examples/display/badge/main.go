package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Badge", 480, 360, 320, 240)
	n := yui.NewValue(3)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Badge(n.AsReadonly(), false),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
