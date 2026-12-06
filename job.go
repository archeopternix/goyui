package yui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"

	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// JobMode distinguishes execution from a simulation implemented by the worker.
type JobMode uint8

const (
	Execute JobMode = iota
	Simulate
)

// JobState describes a job's lifecycle.
type JobState string

const (
	JobIdle       JobState = "Idle"
	JobRunning    JobState = "Running"
	JobCancelling JobState = "Cancelling"
	JobSucceeded  JobState = "Succeeded"
	JobFailed     JobState = "Failed"
	JobCancelled  JobState = "Cancelled"
)

// JobResult is the job's current mode, state, and terminal error.
type JobResult struct {
	Mode  JobMode
	State JobState
	Err   error
}

// Job runs one cancellable worker at a time. Use its controls on the UI thread.
type Job struct {
	app      *App
	cancel   context.CancelFunc
	workers  sync.WaitGroup
	ready    Value[bool]
	active   Value[bool]
	result   Value[JobResult]
	progress Value[float64]
}

// NewJob creates an idle job associated with app's dispatcher.
func NewJob(app *App) *Job {
	return &Job{app: app, ready: NewValue(true), active: NewValue(false),
		result: NewValue(JobResult{State: JobIdle}), progress: NewValue(float64(0))}
}

// Ready reports whether another run can start.
func (j *Job) Ready() state.ReadonlySignal[bool] { return j.ready.AsReadonly() }

// Active reports whether cancellation can still be requested.
func (j *Job) Active() state.ReadonlySignal[bool] { return j.active.AsReadonly() }

// Result exposes state and terminal errors on the UI thread.
func (j *Job) Result() state.ReadonlySignal[JobResult] { return j.result.AsReadonly() }

// Progress exposes normalized progress on the UI thread.
func (j *Job) Progress() state.ReadonlySignal[float64] { return j.progress.AsReadonly() }

// Start runs work with a cancellable context. Capture input values before calling
// Start. The worker must return after its cleanup and all progress reports finish.
func (j *Job) Start(ctx context.Context, mode JobMode, work func(context.Context, *JobRun) error) error {
	if j.cancel != nil {
		return errors.New("job is already active")
	}
	if work == nil {
		return errors.New("job has no worker")
	}
	if mode != Execute && mode != Simulate {
		return fmt.Errorf("unknown job mode %d", mode)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-j.app.done:
		return errors.New("application closed")
	default:
	}
	ctx, cancel := context.WithCancel(ctx)
	j.cancel = cancel
	j.ready.Set(false)
	j.progress.Set(0)
	j.result.Set(JobResult{Mode: mode, State: JobRunning})
	j.active.Set(true)

	run := &JobRun{mode: mode, job: j}
	j.workers.Go(func() {
		defer cancel()
		err := work(ctx, run)
		if err == nil {
			err = ctx.Err()
		}
		result := JobResult{Mode: mode, State: JobSucceeded, Err: err}
		switch {
		case isJobCancellation(err):
			result.State = JobCancelled
		case err != nil:
			result.State = JobFailed
		}
		// The run context may be cancelled. Completion still belongs on the UI thread.
		_ = j.app.Post(context.Background(), func() {
			j.active.Set(false)
			if result.State == JobSucceeded {
				j.progress.Set(1)
			}
			j.result.Set(result)
			j.cancel = nil
			j.ready.Set(true)
		})
	})
	return nil
}

func isJobCancellation(err error) bool {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		causes := joined.Unwrap()
		for _, cause := range causes {
			if !isJobCancellation(cause) {
				return false
			}
		}
		return len(causes) != 0
	}
	if cause := errors.Unwrap(err); cause != nil {
		return isJobCancellation(cause)
	}
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// Cancel requests cooperative cancellation on the UI thread.
func (j *Job) Cancel() {
	if !j.active.Get() {
		return
	}
	j.cancel()
	j.active.Set(false)
	result := j.result.Get()
	result.State = JobCancelling
	j.result.Set(result)
}

// CanClose returns false until the current run and its cleanup have completed.
func (j *Job) CanClose() bool { return j.cancel == nil }

// CloseGuard requests cancellation and vetoes close until the job finishes.
func (j *Job) CloseGuard() bool {
	if j.CanClose() {
		return true
	}
	j.Cancel()
	return false
}

// Wait waits for workers after App.Run returns. Cancel the parent context first
// if the app can stop without passing through the close guard.
func (j *Job) Wait() { j.workers.Wait() }

// Reset restores an idle job's state and progress. Call it on the UI thread.
func (j *Job) Reset() error {
	if !j.CanClose() {
		return errors.New("job is already active")
	}
	j.progress.Set(0)
	j.result.Set(JobResult{State: JobIdle})
	return nil
}

// JobActions creates Simulate, Start, and Cancel controls. The start callback
// snapshots the application's inputs and calls Job.Start with the chosen mode.
func JobActions(job *Job, start func(JobMode) error) Component {
	return jobActions(job, start, false)
}

// JobActionsWithRetry distinguishes the first start from a retry after a run.
func JobActionsWithRetry(job *Job, start func(JobMode) error) Component {
	return jobActions(job, start, true)
}

func jobActions(job *Job, start func(JobMode) error, retry bool) Component {
	startButton := Button("Start").Primary().EnabledWhenReadonly(job.Ready()).
		OnClick(func() { job.app.ShowError("Start job", start(Execute)) })
	actions := []Component{
		Button("Simulate").EnabledWhenReadonly(job.Ready()).
			OnClick(func() { job.app.ShowError("Simulate job", start(Simulate)) }),
		startButton, Button("Cancel").EnabledWhenReadonly(job.Active()).OnClick(job.Cancel),
	}
	if retry {
		startButton.EnabledWhenReadonly(mappedSignal[JobResult, bool]{job.Result(),
			func(result JobResult) bool {
				return result.State == JobIdle || result.Mode == Simulate && jobFinished(result.State)
			}})
		retryReady := mappedSignal[JobResult, bool]{job.Result(), func(result JobResult) bool {
			return result.Mode == Execute && jobFinished(result.State)
		}}
		actions = append(actions, Button("Retry").EnabledWhenReadonly(retryReady).
			OnClick(func() { job.app.ShowError("Retry job", start(Execute)) }))
	}
	return Row().Gap(8).Children(actions...)
}

func jobFinished(state JobState) bool {
	return state == JobSucceeded || state == JobFailed || state == JobCancelled
}

// JobProgress displays normalized progress and the current job result.
func JobProgress(job *Job) Component {
	result := job.Result()
	status := Native(func() widget.Widget {
		text := primitives.TextFn(func() string {
			now := result.Get()
			switch {
			case now.State == JobFailed && now.Err != nil:
				return string(now.State) + " · " + now.Err.Error()
			case now.State == JobSucceeded && now.Mode == Simulate:
				return "Simulation complete"
			default:
				return string(now.State)
			}
		})
		return &signalLabel[JobResult]{TextWidget: text, signal: result}
	})
	return Column().Gap(4).Children(status, ProgressBar(job.Progress()))
}

// JobRun is the worker's handle for reporting progress.
type JobRun struct {
	mode   JobMode
	job    *Job
	latest atomic.Uint64
	queued atomic.Bool
}

// Mode indicates whether the worker should execute or simulate.
func (r *JobRun) Mode() JobMode { return r.mode }

// ReportProgress schedules a coalesced update on the UI thread.
func (r *JobRun) ReportProgress(ctx context.Context, fraction float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if math.IsNaN(fraction) || fraction < 0 || fraction > 1 {
		return errors.New("progress must be between zero and one")
	}
	r.latest.Store(math.Float64bits(fraction))
	if !r.queued.CompareAndSwap(false, true) {
		return nil
	}
	if err := r.job.app.Post(context.Background(), func() {
		r.queued.Store(false)
		r.job.progress.Set(math.Float64frombits(r.latest.Load()))
	}); err != nil {
		r.queued.Store(false)
		return err
	}
	return nil
}
