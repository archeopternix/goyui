package main

import (
	"log"
	"image"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Thumbnail", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.Thumbnail(img, "Open photo", 120, func() { log.Println("open") }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
