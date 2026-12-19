package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/business"
)

func main() {
	app := yui.NewDesktop("Kanban Board", 480, 360, 320, 240)
	cards := yui.NewValue([]business.KanbanCard{{ID: "c1", Title: "Write docs", ColumnID: "todo"}})
	cols := []yui.RadioOption{{ID: "todo", Label: "To do"}, {ID: "done", Label: "Done"}}
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		business.KanbanBoard(cols, cards.AsReadonly(), func(card, col string) error { cards.Set([]business.KanbanCard{{ID: card, Title: "Write docs", ColumnID: col}}); return nil }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
