package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Split", 480, 360, 320, 240)
	ratio := yui.NewValue(float32(0.35))
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Split(yui.Text("Left"), yui.Text("Right"), 120, 160, ratio),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
