package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Pagination", 480, 360, 320, 240)
	page := yui.NewValue(1)
	count := yui.NewValue(5)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.Pagination(page, count.AsReadonly(), func(p int) { log.Println(p) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
