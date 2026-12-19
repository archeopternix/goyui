package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Date Range Field", 480, 360, 320, 240)
	rng := yui.NewValue(business.DateRange{})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.DateRangeField("Period", rng, func(r business.DateRange) { log.Println(r.Start.String(), r.End.String()) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
