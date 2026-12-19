package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Form", 480, 360, 320, 240)
	name := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.Form([]business.Field{{ID: "name", Label: "Name", Input: yui.TextField("Name").Bind(name), Required: true}}, func() error { log.Println("submit", name.Get()); return nil }, func() { name.Set("") }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
