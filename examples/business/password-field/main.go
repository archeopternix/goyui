package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Password Field", 480, 360, 320, 240)
	pw := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.PasswordField("Password", pw, func(string) {}),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
