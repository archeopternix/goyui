package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Integer Field", 480, 360, 320, 240)
	age := yui.NewValue(18)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.IntegerField("Age", age, 0, 120, func(n int) { log.Println(n) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
