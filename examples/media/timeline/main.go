package main

import (
	"log"
	"time"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Timeline", 480, 360, 320, 240)
	dur := yui.NewValue(90 * time.Second)
	pos := yui.NewValue(time.Duration(0))
	sel := yui.NewValue(media.TimeRange{})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.Timeline(dur.AsReadonly(), pos, sel, func(d time.Duration) { log.Println(d) }, func(r media.TimeRange) { log.Println(r.Start, r.End) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
