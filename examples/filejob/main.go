// Command filejob exercises GoYUI's public file selection, job, and log APIs.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	yui "github.com/archeopternix/goyui"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	file, err := os.CreateTemp("", "goyui-filejob-*.log")
	if err != nil {
		return fmt.Errorf("create temporary log: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close(), os.Remove(file.Name())) }()

	app := yui.New()
	job := yui.NewJob(app)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		job.Wait()
	}()

	input, output := yui.NewValue(""), yui.NewValue("")
	filePicker := yui.FilePicker(app, "Choose input", input, ".txt", ".md")
	directoryPicker := yui.DirectoryPicker(app, "Choose output directory", output)
	unregister := filePicker.AcceptWindowDrops(job.Ready().Get)
	defer unregister()

	fail := yui.NewValue(false)
	status := yui.NewValue("Choose a text or Markdown file, or drop it anywhere in the window.")
	closeRequested := false
	unsubscribe := job.Ready().SubscribeForever(func(ready bool) {
		if ready && closeRequested {
			status.Set("The job stopped. You can close the window.")
			closeRequested = false
		}
	})
	defer unsubscribe()

	start := func(mode yui.JobMode) error {
		source, destination, injectFailure := input.Get(), output.Get(), fail.Get()
		if source == "" || destination == "" {
			return errors.New("choose an input file and output directory")
		}
		return job.Start(ctx, mode, func(ctx context.Context, run *yui.JobRun) error {
			return process(ctx, run, file, source, destination, injectFailure)
		})
	}

	closeGuard := func() bool {
		if job.CloseGuard() {
			return true
		}
		closeRequested = true
		status.Set("Cancelling the job before closing.")
		return false
	}
	view := yui.Window("GoYUI file job").Size(840, 720).OnClose(closeGuard).Children(
		yui.Scroll().Padding(20).Gap(12).Children(
			yui.StatusBar(status),
			yui.Row().Gap(8).Children(
				filePicker.Button().EnabledWhenReadonly(job.Ready()),
				directoryPicker.Button().EnabledWhenReadonly(job.Ready()),
			),
			yui.BoundLabel(input), yui.BoundLabel(output),
			yui.Panel().Gap(8).Children(
				yui.Checkbox("Fail at item 20", fail),
				yui.JobActions(job, start),
				yui.JobProgress(job),
			),
			yui.Separator(),
			yui.LogViewer(app, file),
		),
	)
	return app.RunWindow(view)
}

func process(ctx context.Context, run *yui.JobRun, file *os.File, source, destination string, fail bool) (err error) {
	if err := file.Truncate(0); err != nil {
		return fmt.Errorf("reset run log: %w", err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		return fmt.Errorf("rewind run log: %w", err)
	}
	defer func() {
		message := "Completed."
		if err != nil {
			message = err.Error()
		}
		if _, writeErr := fmt.Fprintln(file, message); writeErr != nil {
			err = errors.Join(err, fmt.Errorf("write terminal log entry: %w", writeErr))
		}
	}()
	inputInfo, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("check input: %w", err)
	}
	if !inputInfo.Mode().IsRegular() {
		return errors.New("input is no longer a regular file")
	}
	outputInfo, err := os.Stat(destination)
	if err != nil {
		return fmt.Errorf("check output directory: %w", err)
	}
	if !outputInfo.IsDir() {
		return errors.New("output path is no longer a directory")
	}
	const total = 50
	if _, err := fmt.Fprintf(file, "Planned %d mock items for %s.\n", total, filepath.Base(source)); err != nil {
		return fmt.Errorf("write job plan: %w", err)
	}
	if run.Mode() == yui.Simulate {
		return ctx.Err()
	}

	ticker := time.NewTicker(60 * time.Millisecond)
	defer ticker.Stop()
	for item := 1; item <= total; item++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
		if fail && item == 20 {
			return errors.New("injected failure at item 20")
		}
		if _, err := fmt.Fprintf(file, "Processed mock item %02d of %02d and recorded the result.\n", item, total); err != nil {
			return fmt.Errorf("write progress log: %w", err)
		}
		if err := run.ReportProgress(ctx, float64(item)/total); err != nil {
			return err
		}
	}
	return nil
}
