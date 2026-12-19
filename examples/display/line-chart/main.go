package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Line Chart", 480, 360, 320, 240)
	pts := yui.NewValue([]float64{10, 40, 25, 70})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.LineChart("CPU %", pts.AsReadonly(), 60),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
