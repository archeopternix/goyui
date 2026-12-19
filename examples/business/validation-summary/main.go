package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Validation Summary", 480, 360, 320, 240)
	issues := yui.NewValue([]business.FieldIssue{{ID: "email", Label: "Email", Message: "Invalid address"}})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.ValidationSummary(issues, func(id string) { log.Println(id) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
