package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Date Field", 480, 360, 320, 240)
	day := yui.NewValue(business.Date{})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.DateField("Due date", day, func(d business.Date) { log.Println(d.String()) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
