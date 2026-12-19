package main

import (
	"log"
	"image"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Color Adjustment", 480, 360, 320, 240)
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	cs := yui.NewValue(media.ColorSettings{})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.ColorAdjustment(img, "Adjust", cs, nil, func(s media.ColorSettings) error { log.Println(s); return nil }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
