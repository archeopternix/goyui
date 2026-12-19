package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Toolbar", 480, 360, 320, 240)

	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Toolbar(36, yui.ToolAction{Label: "New", Action: func() { log.Println("new") }}, yui.ToolAction{Label: "Save", Action: func() { log.Println("save") }}),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
