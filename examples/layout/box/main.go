package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Box", 480, 360, 320, 240)

	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Box(yui.BoxStyle{PaddingX: 12, PaddingY: 12, Gap: 6, Radius: 6, Surface: yui.AccentTint, Border: true}, yui.Text("Boxed content")),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
