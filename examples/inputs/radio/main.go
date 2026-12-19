package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Radio", 480, 360, 320, 240)
	plan := yui.NewValue("basic")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Radio("Plan", []yui.RadioOption{{ID: "basic", Label: "Basic"}, {ID: "pro", Label: "Pro"}}, plan, func(id string) { log.Println(id) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
