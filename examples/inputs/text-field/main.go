package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Text Field", 480, 360, 320, 240)
	name := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.TextField("Name").Placeholder("Your name").Bind(name).OnSubmit(func(s string) { log.Println(s) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
