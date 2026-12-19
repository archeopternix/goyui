package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Status Bar", 480, 360, 320, 240)
	msg := yui.NewValue("Ready")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.StatusBar(msg.AsReadonly()),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
