package main

import (
	"log"
	"image"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Image Gallery", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	items := []media.GalleryImage{{ID: "1", Label: "Blank", Image: img}}
	sel := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.ImageGallery("Photos", items, sel, func(id string) { log.Println("select", id) }, func(id string) { log.Println("open", id) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
