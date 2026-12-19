package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Chip", 480, 360, 320, 240)
	on := yui.NewValue(true)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Chip("Urgent", on, func(b bool) { log.Println(b) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
