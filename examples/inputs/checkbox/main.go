package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Checkbox", 480, 360, 320, 240)
	on := yui.NewValue(false)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.CheckboxWith("Subscribe", on, yui.CheckboxOptions{OnChange: func(v bool) { log.Println(v) }}),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
