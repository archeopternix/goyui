package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Wizard", 480, 360, 320, 240)
	step := yui.NewValue(0)
	steps := []yui.WizardStep{{Title: "Name", Content: yui.TextField("Name")}, {Title: "Done", Content: yui.Text("All set")}}
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Wizard(step, steps, func(i int) { log.Println("step", i) }, func() { log.Println("finish") }, func() { log.Println("cancel") }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
