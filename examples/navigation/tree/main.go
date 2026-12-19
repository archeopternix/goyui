package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Tree", 480, 360, 320, 240)
	root := yui.NewValue(yui.TreeNode{ID: "root", Label: "Project", Expanded: true, Children: []yui.TreeNode{{ID: "src", Label: "src"}}})
	sel := yui.NewValue("")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Tree("Files", root.AsReadonly(), sel, func(id string) { log.Println(id) }),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
