package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Text Area", 480, 360, 320, 240)
	notes := yui.NewValue("Line one")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.TextArea("Notes", notes),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
