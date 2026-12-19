package main

import (
	"log"
	"image"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Image Comparison", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	split := yui.NewValue(float32(0.5))
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.ImageComparison(img, img, "Before and after", split, func(f float32) { log.Println(f) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
