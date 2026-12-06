package showcase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	yui "github.com/archeopternix/goyui"
)

type jobDemo struct {
	studio                     *studio
	job                        *yui.Job
	file                       *os.File
	unsubscribe                func()
	status, details, itemCount yui.Value[string]
	fail                       yui.Value[bool]
	indicator                  *yui.Region
	logPane                    *yui.Region
	logView                    *yui.LogViewState
	total                      int
}

func newJobDemo(s *studio) (*jobDemo, error) {
	file, err := os.CreateTemp("", "goyui-studio-jobs-*.log")
	if err != nil {
		return nil, fmt.Errorf("create job log fixture: %w", err)
	}
	d := &jobDemo{studio: s, job: yui.NewJob(s.app), file: file,
		logView: &yui.LogViewState{},
		status:  yui.NewValue("Idle"), details: yui.NewValue(""), itemCount: yui.NewValue("50"), fail: yui.NewValue(false)}
	d.unsubscribe = d.job.Result().SubscribeForever(d.updateResult)
	return d, nil
}

func (d *jobDemo) dispose() {
	d.unsubscribe()
	d.job.Wait()
	if err := d.file.Close(); err != nil {
		log.Printf("close job log: %v", err)
	}
	if err := os.Remove(d.file.Name()); err != nil {
		log.Printf("remove job log: %v", err)
	}
}

func (d *jobDemo) reset() {
	if !d.job.CanClose() {
		d.details.Set("Cancel the active job before resetting.")
		return
	}
	if err := d.file.Truncate(0); err != nil {
		d.details.Set(err.Error())
		return
	}
	if err := d.job.Reset(); err != nil {
		d.details.Set(err.Error())
		return
	}
	d.details.Set("")
	d.itemCount.Set("50")
	d.fail.Set(false)
	d.logView = &yui.LogViewState{}
	if d.logPane != nil {
		d.studio.replace(d.logPane, yui.LogViewerWithState(d.studio.app, d.file, d.logView))
	}
}

func (d *jobDemo) start(mode yui.JobMode) error {
	total, err := boundedInt("Item count", d.itemCount.Get(), 1, 500)
	fail := d.fail.Get()
	if err == nil && fail && total < 20 {
		err = errors.New("Use at least 20 items for the injected failure.")
	}
	if err != nil {
		d.details.Set(err.Error())
		d.studio.events.record(jobsID, "job.options", "validation", err.Error(), "Warning")
		return nil
	}
	d.total = total
	return d.job.Start(d.studio.ctx, mode, func(ctx context.Context, run *yui.JobRun) error {
		return d.process(ctx, run, total, fail)
	})
}

func (d *jobDemo) updateResult(result yui.JobResult) {
	s := d.studio
	d.status.Set(string(result.State))
	if d.indicator != nil && s.page.Get() == jobsID {
		s.replace(d.indicator, d.progressIndicator(result.State))
	}
	message, id, action, severity := "", "job.run", "complete", "Info"
	switch result.State {
	case yui.JobIdle:
		return
	case yui.JobRunning:
		message, action = fmt.Sprintf("Processing %d mock items.", d.total), "start"
		if result.Mode == yui.Simulate {
			message, id = fmt.Sprintf("Planning %d mock items.", d.total), "job.simulate"
		}
	case yui.JobCancelling:
		message, id, action, severity = "Cancelling the job.", "job.cancel", "request", "Warning"
	case yui.JobSucceeded:
		message, action = fmt.Sprintf("Completed %d items.", d.total), "succeeded"
		if result.Mode == yui.Simulate {
			message, id, action = fmt.Sprintf("Simulation planned %d items.", d.total), "job.simulate", "complete"
		}
	case yui.JobCancelled:
		message, action, severity = "Job cancelled.", "cancelled", "Warning"
	case yui.JobFailed:
		message, action, severity = result.Err.Error(), "failed", "Error"
	}
	d.details.Set(message)
	if s.closeRequested && (result.State == yui.JobCancelled || result.State == yui.JobFailed || result.State == yui.JobSucceeded) {
		s.closeRequested = false
		s.message.Set("The job stopped. You can close Studio.")
	}
	s.events.record(jobsID, id, action, message, severity)
}

func (d *jobDemo) process(ctx context.Context, run *yui.JobRun, total int, fail bool) (err error) {
	if err := d.file.Truncate(0); err != nil {
		return fmt.Errorf("reset run log: %w", err)
	}
	if _, err := d.file.Seek(0, 0); err != nil {
		return fmt.Errorf("rewind run log: %w", err)
	}
	write := func(format string, args ...any) error {
		_, err := fmt.Fprintf(d.file, format+"\n", args...)
		return err
	}
	if run.Mode() == yui.Simulate {
		if err := ctx.Err(); err != nil {
			return err
		}
		return write("Simulation planned %d items.", total)
	}
	defer func() {
		message := fmt.Sprintf("Completed %d items.", total)
		if err != nil {
			message = err.Error()
		}
		if writeErr := write("%s", message); writeErr != nil {
			err = errors.Join(err, fmt.Errorf("write terminal log entry: %w", writeErr))
		}
	}()
	if err := write("Started %d items.", total); err != nil {
		return err
	}
	ticker := time.NewTicker(60 * time.Millisecond)
	defer ticker.Stop()
	for i := 1; i <= total; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if fail && i == 20 {
			return errors.New("Injected failure at item 20.")
		}
		if err := write("Processed item %03d of %03d. Mock result recorded.", i, total); err != nil {
			return err
		}
		if err := run.ReportProgress(ctx, float64(i)/float64(total)); err != nil {
			return err
		}
	}
	return nil
}

func (d *jobDemo) inspector() yui.Component {
	return yui.Column().Gap(10).Children(
		yui.TextField("Item count · 1–500").Bind(d.itemCount).MaxLength(5).DisabledWhen(func() bool { return !d.job.Ready().Get() }),
		yui.CheckboxWith("Fail at item 20", d.fail, yui.CheckboxOptions{EnabledWhen: d.job.Ready()}),
		label("Job state · read-only"), yui.BoundLabel(d.status))
}

func (d *jobDemo) progressIndicator(state yui.JobState) yui.Component {
	return yui.Indicator(28, d.job.Progress(), state == yui.JobRunning || state == yui.JobCancelling)
}

func (d *jobDemo) preview() yui.Component {
	progress := d.job.Progress()
	d.indicator = yui.NewRegion(d.progressIndicator(d.job.Result().Get().State))
	d.logPane = yui.NewRegion(yui.LogViewerWithState(d.studio.app, d.file, d.logView))
	return yui.Column().Padding(22).Gap(14).Children(heading("Background jobs"),
		card(label("Mock conversion"), yui.JobActionsWithRetry(d.job, d.start),
			yui.Row().Align(yui.Center).Gap(10).Children(d.indicator, yui.BoundLabel(d.status),
				yui.TextFunc(func() string { return fmt.Sprintf("%.0f%%", progress.Get()*100) }, yui.Observe(progress))),
			yui.ProgressBarWithLabel(progress, false), yui.BoundLabel(d.details)), d.logPane)
}
