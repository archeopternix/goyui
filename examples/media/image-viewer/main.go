package main

import (
	"log"
	"image"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Image Viewer", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 320, 200))
	src := yui.NewValue[image.Image](img)
	view := yui.NewValue(media.ImageView{Zoom: 1})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.ImageViewer(src.AsReadonly(), "Preview", view, func(v media.ImageView) { log.Println(v.Zoom) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
