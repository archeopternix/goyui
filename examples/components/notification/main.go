package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Notification", 480, 360, 320, 240)

	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.NotificationWithSeverity(yui.NotificationWarning, "Disk almost full", "Less than 5 GB left.", func() { log.Println("acknowledged") }, func() { log.Println("dismissed") }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
