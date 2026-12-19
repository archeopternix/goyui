package main

import (
	"log"
	"context"
	"time"
	yui "github.com/archeopternix/goyui"

)

func main() {
	app := yui.NewDesktop("Job Actions", 480, 360, 320, 240)
	job := yui.NewJob(app)
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		yui.Column().Gap(8).Children(yui.JobActions(job, func(mode yui.JobMode) error { return job.Start(context.Background(), mode, func(ctx context.Context, run *yui.JobRun) error { for i := 1; i <= 10; i++ { if err := run.ReportProgress(ctx, float64(i)/10); err != nil { return err }; time.Sleep(200 * time.Millisecond) }; return nil }) }), yui.JobProgress(job)),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
