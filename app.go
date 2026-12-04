// Package yui provides GoYUI's native application and state primitives.
package yui

import (
	"context"
	"errors"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/widget"
)

// Value is an observable value usable by native widget bindings.
type Value[T any] = state.Signal[T]

// NewValue creates an observable value initialized to initial.
func NewValue[T any](initial T) Value[T] { return state.NewSignal(initial) }

// App owns a native desktop window and dispatches work to its UI thread.
type App struct {
	host    *gogpu.App
	ui      *app.App
	pending chan func()
	done    chan struct{}
}

// NewApp creates an application with the given window size and theme.
func NewApp(title string, width, height, minWidth, minHeight int, palette *theme.Theme) *App {
	host := gogpu.NewApp(gogpu.DefaultConfig().WithTitle(title).
		WithSize(width, height).WithMinSize(minWidth, minHeight))
	a := &App{
		host: host,
		ui: app.New(app.WithWindowProvider(host), app.WithPlatformProvider(host),
			app.WithEventSource(host.EventSource()), app.WithTheme(palette)),
		pending: make(chan func(), 64),
		done:    make(chan struct{}),
	}
	host.OnUpdate(func(float64) {
		for range cap(a.pending) {
			select {
			case fn := <-a.pending:
				fn()
			default:
				return
			}
		}
		if len(a.pending) > 0 {
			host.RequestRedraw()
		}
	})
	return a
}

// Post queues fn on the UI thread, waking an idle window. Call it from a worker.
func (a *App) Post(ctx context.Context, fn func()) error {
	select {
	case <-a.done:
		return errors.New("application closed")
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	select {
	case <-a.done:
		return errors.New("application closed")
	case <-ctx.Done():
		return ctx.Err()
	case a.pending <- func() {
		if ctx.Err() == nil {
			fn()
		}
	}:
		a.host.RequestRedraw()
		return nil
	}
}

// Run runs the application on the calling thread. Call it from main once.
func (a *App) Run() error {
	defer close(a.done)
	return desktop.Run(a.host, a.ui)
}

// SetRoot mounts the root widget on the UI thread.
func (a *App) SetRoot(root widget.Widget) { a.ui.SetRoot(root) }

// SetTheme changes the window palette on the UI thread.
func (a *App) SetTheme(palette *theme.Theme) { a.ui.SetTheme(palette) }

// Context returns the window context for focus, overlays and invalidation.
func (a *App) Context() widget.Context { return a.ui.Window().Context() }

// OnResize installs a callback for logical window resize events.
func (a *App) OnResize(fn func(width, height int)) { a.host.OnResize(fn) }

// OnCloseRequest installs a handler that returns whether the window may close.
func (a *App) OnCloseRequest(fn func() bool) {
	a.host.OnSurfaceAvailable(func() { a.host.PrimaryWindow().SetOnClose(fn) })
}

// Close requests a native window close.
func (a *App) Close() { a.host.Close() }
