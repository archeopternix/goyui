package main

import (
	"log"

	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Job Progress", 480, 360, 320, 240)
	job := yui.NewJob(app)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.JobProgress(job),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
