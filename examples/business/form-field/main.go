package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Form Field", 480, 360, 320, 240)
	msg := yui.NewValue("Required")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.FormField(business.Field{ID: "name", Label: "Name", Input: yui.TextField("Name"), Required: true}, msg),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
