package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Collapsible", 480, 360, 320, 240)
	open := yui.NewValue(true)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Collapsible("Details", open, yui.Text("Hidden text"), func(b bool) { log.Println(b) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
