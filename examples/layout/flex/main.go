package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Flex", 480, 360, 320, 240)

	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Flex(8, true, yui.Start, yui.FlexItem{Content: yui.Button("Wide"), Grow: 2}, yui.FlexItem{Content: yui.Button("Narrow"), Grow: 1}),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
