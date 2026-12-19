package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Popover", 480, 360, 320, 240)

	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Popover("Info", yui.Text("More information"), func() { log.Println("shown") }, func() { log.Println("hidden") }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
