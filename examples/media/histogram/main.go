package main

import (
	"log"
	"context"
	"image"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Histogram", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	bins, err := media.ImageHistogram(context.Background(), img, 1000)
	if err != nil { log.Fatal(err) }
	bv := yui.NewValue(bins)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.Histogram("Luminance", bv),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
