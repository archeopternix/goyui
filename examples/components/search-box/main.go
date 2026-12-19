package main

import (
	"log"
	"context"
	"time"
	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Search Box", 480, 360, 320, 240)
	q := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		app.SearchBox(context.Background(), "Search", q, 300*time.Millisecond, func(s string) { log.Println("search", s) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
