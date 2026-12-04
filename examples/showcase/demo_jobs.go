package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/progress"
	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

const logPageSize = 12

type jobDemo struct {
	studio    *studio
	file      *os.File
	worker    sync.WaitGroup
	cancel    context.CancelFunc
	busy      yui.Value[bool]
	status    yui.Value[string]
	details   yui.Value[string]
	itemCount yui.Value[string]
	fail      yui.Value[bool]
	progress  yui.Value[float64]
	lines     yui.Value[[]string]
	logOffset yui.Value[int]
	liveTail  yui.Value[bool]
	indicator *yui.Pane
	logPane   *yui.Pane
	logOpen   bool
}

func newJobDemo(s *studio) (*jobDemo, error) {
	file, err := os.CreateTemp("", "goyui-studio-jobs-*.log")
	if err != nil {
		return nil, fmt.Errorf("create job log fixture: %w", err)
	}
	return &jobDemo{
		studio: s, file: file, busy: yui.NewValue(false), status: yui.NewValue("Idle"),
		details: yui.NewValue(""), itemCount: yui.NewValue("50"), fail: yui.NewValue(false),
		progress: yui.NewValue(float64(0)), lines: yui.NewValue[[]string](nil),
		logOffset: yui.NewValue(0), liveTail: yui.NewValue(true),
	}, nil
}

func (d *jobDemo) dispose() {
	if d.cancel != nil {
		d.cancel()
	}
	d.worker.Wait()
	if err := d.file.Close(); err != nil {
		log.Printf("close job log: %v", err)
	}
	if err := os.Remove(d.file.Name()); err != nil {
		log.Printf("remove job log: %v", err)
	}
}

func (d *jobDemo) reset() {
	if d.busy.Get() {
		d.details.Set("Cancel the active job before resetting.")
		return
	}
	d.status.Set("Idle")
	d.details.Set("")
	d.itemCount.Set("50")
	d.fail.Set(false)
	d.progress.Set(0)
	d.lines.Set(nil)
	d.logOffset.Set(0)
	d.liveTail.Set(true)
	d.logOpen = false
	d.logPane.Replace(d.logPanel())
}

func (d *jobDemo) options() (int, bool, error) {
	total, err := boundedInt("Item count", d.itemCount.Get(), 1, 500)
	if err != nil {
		return 0, false, err
	}
	fail := d.fail.Get()
	if fail && total < 20 {
		return 0, false, fmt.Errorf("Use at least 20 items for the injected failure.")
	}
	return total, fail, nil
}

func (d *jobDemo) run(simulate bool) {
	if d.busy.Get() {
		return
	}
	total, fail, err := d.options()
	if err != nil {
		d.details.Set(err.Error())
		d.studio.events.record(jobsID, "job.options", "validation", err.Error(), "Warning")
		return
	}
	if simulate {
		message := fmt.Sprintf("Simulation planned %d items.", total)
		d.details.Set(message)
		d.studio.events.record(jobsID, "job.simulate", "complete", message, "Info")
		return
	}

	ctx, cancel := context.WithCancel(d.studio.ctx)
	d.cancel = cancel
	d.busy.Set(true)
	d.status.Set("Running")
	d.details.Set(fmt.Sprintf("Processing %d mock items.", total))
	d.progress.Set(0)
	lines := make([]string, 1, total+2)
	lines[0] = fmt.Sprintf("Started %d items.", total)
	d.lines.Set(lines)
	d.logOffset.Set(0)
	d.liveTail.Set(true)
	d.refreshIndicator()
	d.studio.events.record(jobsID, "job.run", "start", strconv.Itoa(total)+" items", "Info")
	d.worker.Go(func() { d.process(ctx, total, fail) })
}

func (d *jobDemo) process(ctx context.Context, total int, fail bool) {
	outcome, message := "Succeeded", fmt.Sprintf("Completed %d items.", total)
	injected := errors.New("Injected failure at item 20.")
	write := func(line string) error {
		_, err := fmt.Fprintln(d.file, line)
		return err
	}
	run := func() error {
		if err := d.file.Truncate(0); err != nil {
			return err
		}
		if _, err := d.file.Seek(0, 0); err != nil {
			return err
		}
		if err := write(fmt.Sprintf("Started %d items.", total)); err != nil {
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
				return injected
			}
			line := fmt.Sprintf("Processed item %03d of %03d", i, total)
			if err := write(line); err != nil {
				return err
			}
			if err := d.studio.app.Post(d.studio.ctx, func() {
				d.progress.Set(float64(i) / float64(total))
				d.lines.Set(append(d.lines.Get(), line))
			}); err != nil {
				return err
			}
		}
		return nil
	}
	if err := run(); err != nil {
		if ctx.Err() != nil {
			outcome, message = "Cancelled", "Job cancelled."
		} else {
			outcome, message = "Failed", "Job failed."
			if errors.Is(err, injected) {
				message = err.Error()
			} else {
				log.Printf("mock job: %v", err)
			}
		}
	}
	if err := write(message); err != nil {
		log.Printf("write terminal job log entry: %v", err)
	}
	_ = d.studio.app.Post(d.studio.ctx, func() {
		d.cancel()
		d.cancel = nil
		d.busy.Set(false)
		d.status.Set(outcome)
		d.details.Set(message)
		if d.studio.closeRequested {
			d.studio.closeRequested = false
			d.studio.message.Set("The job stopped. You can close Studio.")
		}
		d.lines.Set(append(d.lines.Get(), message))
		d.refreshIndicator()
		severity := "Info"
		if outcome == "Failed" {
			severity = "Error"
		}
		d.studio.events.record(jobsID, "job.run", strings.ToLower(outcome), message, severity)
	})
}

func (d *jobDemo) cancelRun() {
	if d.cancel == nil || d.status.Get() == "Cancelling" {
		return
	}
	d.status.Set("Cancelling")
	d.cancel()
	d.studio.events.record(jobsID, "job.cancel", "request", "", "Warning")
}

func (d *jobDemo) refreshIndicator() {
	if d.studio.page.Get() == jobsID && d.indicator != nil {
		d.indicator.Replace(d.makeIndicator())
	}
}

func (d *jobDemo) makeIndicator() widget.Widget {
	return progress.New(progress.Indeterminate(d.busy.Get()), progress.ValueSignal(d.progress), progress.Size(28),
		progress.PainterOpt(material3.ProgressPainter{Theme: d.studio.widgetTheme}))
}

func (d *jobDemo) inspector() widget.Widget {
	return primitives.VBox(label("Item count · 1–500"),
		d.studio.field(textfield.ValueSignal(d.itemCount), textfield.MaxLength(5), textfield.A11yLabel("Mock job item count"),
			textfield.DisabledFn(d.busy.Get)),
		checkbox.New(checkbox.Label("Fail at item 20"), checkbox.CheckedSignal(d.fail), checkbox.DisabledSignal(d.busy),
			checkbox.PainterOpt(material3.CheckboxPainter{Theme: d.studio.widgetTheme})),
		label("Job state · read-only"), bindText(primitives.TextFn(d.status.Get), watch(d.status))).
		Gap(10).CrossAlign(primitives.CrossAxisStretch)
}

func (d *jobDemo) preview() widget.Widget {
	s := d.studio
	d.indicator = yui.Slot(d.makeIndicator())
	actions := wrapping(s.action("Simulate", func() { d.run(true) }, button.DisabledSignal(d.busy)),
		s.action("Start", func() { d.run(false) }, button.VariantOpt(button.Filled),
			button.DisabledFn(func() bool { return d.status.Get() != "Idle" })),
		s.action("Cancel", d.cancelRun, button.DisabledFn(func() bool { return d.status.Get() != "Running" })),
		s.action("Retry", func() { d.run(false) }, button.DisabledFn(func() bool { return d.busy.Get() || d.status.Get() == "Idle" })))
	d.logPane = yui.Slot(d.logPanel())
	return primitives.VBox(heading("Background jobs"),
		s.card(label("Mock conversion"), actions,
			primitives.HBox(d.indicator, bindText(primitives.TextFn(d.status.Get).Bold(), watch(d.status)),
				bindText(primitives.TextFn(func() string { return fmt.Sprintf("%.0f%%", d.progress.Get()*100) }), watch(d.progress))).
				Gap(10).CrossAlign(primitives.CrossAxisCenter),
			progressbar.New(progressbar.ValueSignal(d.progress), progressbar.Height(12),
				progressbar.PainterOpt(material3.ProgressBarPainter{Theme: s.widgetTheme})),
			bindText(primitives.TextFn(d.details.Get).FontSize(13), watch(d.details))),
		d.logPane).
		Gap(14).Padding(22).CrossAlign(primitives.CrossAxisStretch)
}

func (d *jobDemo) logRows(count int, get func() []string) widget.Widget {
	rows := make([]widget.Widget, 0, count)
	for i := range count {
		rows = append(rows, bindText(primitives.TextFn(func() string {
			values := get()
			if i < len(values) {
				return values[i]
			}
			return " "
		}).FontFamily("Consolas").FontSize(13), watch(d.lines), watch(d.logOffset), watch(d.liveTail)))
	}
	return primitives.VBox(rows...).Gap(4)
}

func (d *jobDemo) logPage() []string {
	lines := d.lines.Get()
	offset := d.logOffset.Get()
	if d.liveTail.Get() {
		offset = max(0, len(lines)-logPageSize)
	}
	offset = min(offset, max(0, len(lines)-logPageSize))
	return lines[offset:min(len(lines), offset+logPageSize)]
}

func (d *jobDemo) moveLogPage(direction int) {
	offset := d.logOffset.Get()
	last := max(0, len(d.lines.Get())-logPageSize)
	if d.liveTail.Get() {
		offset = last
		d.liveTail.Set(false)
	}
	d.logOffset.Set(max(0, min(last, offset+direction*logPageSize)))
}

func (d *jobDemo) logPanel() widget.Widget {
	s := d.studio
	if !d.logOpen {
		tail := d.logRows(5, func() []string {
			lines := d.lines.Get()
			return lines[max(0, len(lines)-5):]
		})
		return s.card(primitives.HBox(label("Latest log entries"), s.action("Open log", d.toggleLog)).
			Gap(14).CrossAlign(primitives.CrossAxisCenter), tail)
	}
	return s.card(primitives.HBox(label("Job log"), s.action("Close log", d.toggleLog)).
		Gap(14).CrossAlign(primitives.CrossAxisCenter), wrapping(
		s.action("Previous", func() { d.moveLogPage(-1) }),
		s.action("Next", func() { d.moveLogPage(1) }),
		s.action("Live tail", func() { d.liveTail.Set(true) }),
		s.action("Copy page", func() {
			widget.ClipboardWrite(strings.Join(d.logPage(), "\n"))
			s.message.Set("Log page copied.")
		})),
		bindText(primitives.TextFn(func() string {
			total := len(d.lines.Get())
			if d.liveTail.Get() {
				return fmt.Sprintf("Live tail · %d lines", total)
			}
			if total == 0 {
				return "No log entries"
			}
			start := min(d.logOffset.Get(), max(0, total-logPageSize))
			return fmt.Sprintf("Lines %d–%d of %d", start+1, min(total, start+logPageSize), total)
		}), watch(d.lines), watch(d.logOffset), watch(d.liveTail)), d.logRows(logPageSize, d.logPage))
}

func (d *jobDemo) toggleLog() {
	d.logOpen = !d.logOpen
	d.logPane.Replace(d.logPanel())
}
