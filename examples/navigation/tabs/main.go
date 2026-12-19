package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Tabs", 480, 360, 320, 240)
	tab := yui.NewValue(0)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Tabs([]yui.Tab{{Label: "One", Content: yui.Text("First")}, {Label: "Two", Content: yui.Text("Second")}}, tab, func(i int) { log.Println(i) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
