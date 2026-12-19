package main

import (
	"log"
	"os"
	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Log Viewer", 480, 360, 320, 240)
	f, err := os.CreateTemp("", "goyui-log-*.txt")
	if err != nil { log.Fatal(err) }
	defer os.Remove(f.Name())
	defer f.Close()
	f.WriteString("first entry\n")
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.LogViewer(app, f),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
