package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Directory Picker", 480, 360, 320, 240)
	dir := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Column().Gap(6).Children(yui.DirectoryPicker(app, "Output folder", dir).Button(), yui.BoundLabel(dir.AsReadonly())),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
