package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Slider", 480, 360, 320, 240)
	vol := yui.NewValue(float32(0.5))
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Slider("Volume", 0, 1, 0.05, vol, func(v float32) { log.Println(v) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
