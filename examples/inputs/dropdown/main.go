package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Dropdown", 480, 360, 320, 240)
	sel := yui.NewValue(0)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.DropdownWith("Colour", "Pick a colour", []string{"Red", "Green"}, sel, func(i int, s string) { log.Println(i, s) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
