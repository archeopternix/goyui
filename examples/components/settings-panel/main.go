package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Settings Panel", 480, 360, 320, 240)
	on := yui.NewValue(false)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.SettingsPanel(yui.Checkbox("Dark mode", on), func() { log.Println("apply") }, func() { log.Println("reset") }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
