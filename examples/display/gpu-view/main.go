package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Gpu View", 480, 360, 320, 240)
	pos := yui.NewValue(0.0)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		app.TriangleView(480, 160, pos.AsReadonly(), func(err error) { log.Println(err) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
