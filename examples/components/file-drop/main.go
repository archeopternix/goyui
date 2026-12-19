package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("File Drop", 480, 360, 320, 240)
	file := yui.NewValue("")
	fp := yui.FilePicker(app, "Drop file", file, "md")
	stop := fp.AcceptWindowDrops(nil)
	defer stop()
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Column().Gap(6).Children(fp.Button(), yui.BoundLabel(file.AsReadonly())),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
