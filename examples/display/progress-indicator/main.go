package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Progress Indicator", 480, 360, 320, 240)
	p := yui.NewValue(0.4)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Indicator(32, p.AsReadonly(), false),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
