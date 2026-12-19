package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Address Form", 480, 360, 320, 240)
	addr := yui.NewValue(business.Address{Country: "DE"})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.AddressForm("Shipping", addr, []yui.RadioOption{{ID: "DE", Label: "Germany"}, {ID: "AT", Label: "Austria"}}, nil, nil, func(a business.Address) error { log.Println(a.Line1); return nil }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
