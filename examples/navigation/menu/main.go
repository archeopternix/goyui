package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Menu", 480, 360, 320, 240)

	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.MenuBar(yui.MenuItem{Label: "File", Children: []yui.MenuItem{{Label: "Save", Action: func() { log.Println("save") }}, {Label: "Quit", Action: func() { app.Close() }}}}),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
