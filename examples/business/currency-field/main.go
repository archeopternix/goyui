package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Currency Field", 480, 360, 320, 240)
	amt := yui.NewValue(business.Decimal{})
	cur := yui.NewValue("EUR")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.CurrencyField("Price", amt, cur, []string{"EUR", "USD"}, '.', func(d business.Decimal, c string) { log.Println(d.String(), c) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
