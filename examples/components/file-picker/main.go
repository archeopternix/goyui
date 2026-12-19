package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("File Picker", 480, 360, 320, 240)
	file := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Column().Gap(6).Children(yui.FilePicker(app, "Input", file, "md", "txt").Button(), yui.BoundLabel(file.AsReadonly())),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
