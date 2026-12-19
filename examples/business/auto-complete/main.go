package main

import (
	"log"
	"context"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Auto Complete", 480, 360, 320, 240)
	q := yui.NewValue("")
	pick := yui.NewValue(yui.RadioOption{})
	search := func(ctx context.Context, query string) ([]yui.RadioOption, error) { return []yui.RadioOption{{ID: "1", Label: query + " result"}}, nil }
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.AutoComplete(app, context.Background(), "City", q, pick, search, func(o yui.RadioOption) { log.Println(o.ID) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
