package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Stripe", 480, 360, 320, 240)
	sel := yui.NewValue("home")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Stripe([]yui.RadioOption{{ID: "home", Label: "Home"}, {ID: "set", Label: "Settings"}}, sel, func(id string) { log.Println(id) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
