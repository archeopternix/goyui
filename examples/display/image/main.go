package main

import (
	"log"
	"image"
	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Image", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Image(img, "Blank square", 200, 120, 6),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
