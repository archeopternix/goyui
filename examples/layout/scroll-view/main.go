package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Scroll View", 480, 360, 320, 240)

	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.ScrollContent(yui.Column().Gap(4).Children(yui.Text("Row 1"), yui.Text("Row 2"), yui.Text("Row 3"), yui.Text("Row 4"), yui.Text("Row 5"), yui.Text("Row 6"), yui.Text("Row 7"), yui.Text("Row 8"), yui.Text("Row 9"), yui.Text("Row 10"), yui.Text("Row 11"), yui.Text("Row 12"), yui.Text("Row 13"), yui.Text("Row 14"), yui.Text("Row 15"), yui.Text("Row 16"), yui.Text("Row 17"), yui.Text("Row 18"), yui.Text("Row 19"), yui.Text("Row 20")), false, func(x, y float32) { log.Println(y) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
