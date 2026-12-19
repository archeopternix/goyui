package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Decimal Field", 480, 360, 320, 240)
	amt := yui.NewValue(business.Decimal{})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.DecimalField("Amount", amt, '.', func(d business.Decimal) { log.Println(d.String()) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
