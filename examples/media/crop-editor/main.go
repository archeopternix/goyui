package main

import (
	"log"
	"image"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Crop Editor", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	crop := yui.NewValue(image.Rect(0, 0, 100, 100))
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.CropEditor(img, "Crop", crop, nil, func(r image.Rectangle) error { log.Println(r); return nil }, func() { log.Println("cancel") }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
