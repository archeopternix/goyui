package yui

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gpucontext"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/widget"
)

// Value is an observable value usable by native widget bindings.
type Value[T any] = state.Signal[T]

// ReadonlyValue is an observable value without a mutation API.
type ReadonlyValue[T any] = state.ReadonlySignal[T]

// NewValue creates an observable value initialized to initial.
func NewValue[T any](initial T) Value[T] { return state.NewSignal(initial) }

// App owns a native desktop window and dispatches work to its UI thread.
type App struct {
	keys                shortcutSet
	host                atomic.Pointer[gogpu.App]
	ui                  *app.App
	dispatchMu          sync.Mutex
	pending             []func()
	space               chan struct{}
	wake                func()
	done                chan struct{}
	started             atomic.Bool
	design              Theme
	contentStyle        appearanceSource
	appearance          AppearanceOptions
	preferences         systemPreferences
	stopAppearanceWatch func()
	closeRequest        func() bool
	windowWidth         int
	windowHeight        int
}

var errAppClosed = errors.New("application closed")

// Option configures an application created with New.
type Option func(*App)

// WithTheme selects the default design system for RunWindow.
func WithTheme(design Theme) Option { return func(a *App) { a.design = design } }

// New creates an application for use with RunWindow.
func New(opts ...Option) *App {
	a := &App{
		pending: make([]func(), 0, 64),
		space:   make(chan struct{}),
		done:    make(chan struct{}),
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// NewApp creates an application with the given window size and theme.
func NewApp(title string, width, height, minWidth, minHeight int, palette *theme.Theme) *App {
	a := New()
	a.init(gogpu.DefaultConfig().WithTitle(title).
		WithSize(width, height).WithMinSize(minWidth, minHeight), palette)
	return a
}

// NewDesktop creates an application with a sized, resizable native window.
func NewDesktop(title string, width, height, minWidth, minHeight int) *App {
	return NewApp(title, width, height, minWidth, minHeight, nil)
}

// UseTheme selects a design and color mode on the UI thread.
// Accent is an RGB hex value. Zero uses the design's default.
func (a *App) UseTheme(design Theme, dark bool, accent uint32) error {
	mode := LightMode
	if dark {
		mode = DarkMode
	}
	return a.UseAppearance(AppearanceOptions{Profile: design, Mode: mode, Accent: accent & 0xffffff})
}

// UseAppearance changes this window's appearance on the UI thread.
func (a *App) UseAppearance(options AppearanceOptions) error {
	var preferences systemPreferences
	if options.readsSystem() {
		preferences = readSystemPreferences()
	}
	return a.applyAppearance(options, preferences)
}

func (a *App) applyAppearance(options AppearanceOptions, preferences systemPreferences) error {
	style, err := options.resolve(preferences)
	if err != nil {
		return err
	}
	a.appearance, a.preferences = options, preferences
	a.contentStyle.Store(style.fixed)
	host := a.backend()
	markAppearanceLayout(a.ui.Window().Root())
	a.SetTheme(style.fixed.palette)
	if a.started.Load() {
		a.syncAppearanceWatch()
		host.RequestRedraw()
	}
	return nil
}

func markAppearanceLayout(root widget.Widget) {
	if root == nil {
		return
	}
	if cached, ok := root.(interface{ InvalidateLayoutCache() }); ok {
		cached.InvalidateLayoutCache()
	}
	for _, child := range root.Children() {
		markAppearanceLayout(child)
	}
}

func (a *App) resolvedStyle() (painters, error) {
	style := painters{live: &a.contentStyle}
	if a.contentStyle.Load() == nil {
		_, defaults, err := a.design.resolve()
		if err != nil {
			return painters{}, err
		}
		style.fixed = defaults.fixed
	}
	return style, nil
}

// SetContent validates and mounts a component on the UI thread. The current
// root remains mounted if building the replacement fails.
func (a *App) SetContent(content Component) error {
	style, err := a.resolvedStyle()
	if err != nil {
		return err
	}
	root, err := buildContent(content, style)
	if err != nil {
		return err
	}
	a.SetRoot(root)
	return nil
}

func (a *App) init(config gogpu.Config, palette *theme.Theme) *gogpu.App {
	host := gogpu.NewApp(config)
	source := host.EventSource()
	events := appearanceEvents{
		owner:              a,
		EventSource:        source,
		PointerEventSource: source.(gpucontext.PointerEventSource),
		ScrollEventSource:  source.(gpucontext.ScrollEventSource),
		onFocus:            a.refreshSystemAppearance,
	}
	a.ui = app.New(app.WithWindowProvider(host), app.WithPlatformProvider(host),
		app.WithEventSource(events), app.WithTheme(palette))
	host.OnSurfaceAvailable(func() {
		host.PrimaryWindow().SetOnClose(func() bool {
			if a.closeRequest != nil && !a.closeRequest() {
				return false
			}
			a.stopDispatch()
			return true
		})
		if a.windowWidth != 0 {
			host.RequestSize(a.windowWidth, a.windowHeight)
		}
	})
	host.OnUpdate(func(float64) {
		for _, fn := range a.takePending(host.RequestRedraw) {
			fn()
		}
	})
	a.host.Store(host)
	return host
}

// Keep GoGPU/UI's focus handler and its detailed pointer and scroll events.
type appearanceEvents struct {
	owner *App
	gpucontext.EventSource
	gpucontext.PointerEventSource
	gpucontext.ScrollEventSource
	onFocus func()
}

func (e appearanceEvents) OnFocus(fn func(bool)) {
	e.EventSource.OnFocus(func(focused bool) {
		// The native window synthesizes pointer releases before FocusLost.
		// Cancel an unfinished edit before that release could commit it.
		if !focused && e.owner.ui != nil {
			if slider, ok := e.owner.ui.Window().Context().FocusedWidget().(*adjustableSlider); ok {
				slider.finish(true)
			}
		}
		fn(focused)
		if focused {
			e.onFocus()
		} else {
			e.owner.keys.reset()
		}
	})
}

func (a *App) refreshSystemAppearance() {
	if a.appearance.readsSystem() {
		if preferences := readSystemPreferences(); preferences != a.preferences {
			_ = a.applyAppearance(a.appearance, preferences)
		}
	}
}

func (a *App) syncAppearanceWatch() {
	if !a.appearance.readsSystem() {
		a.cancelAppearanceWatch()
		return
	}
	if a.stopAppearanceWatch == nil {
		a.stopAppearanceWatch = watchSystemAppearance(func(ctx context.Context) {
			_ = a.Post(ctx, a.refreshSystemAppearance)
		})
	}
}

func (a *App) cancelAppearanceWatch() {
	if a.stopAppearanceWatch != nil {
		a.stopAppearanceWatch()
		a.stopAppearanceWatch = nil
	}
}

func (a *App) backend() *gogpu.App {
	if host := a.host.Load(); host != nil {
		return host
	}
	return a.init(gogpu.DefaultConfig(), nil)
}

// Post queues fn on the UI thread, waking an idle window. Call it from a worker.
// It returns once queued. Cancellation or app shutdown can discard pending work.
func (a *App) Post(ctx context.Context, fn func()) error {
	if fn == nil {
		return errors.New("nil UI callback")
	}
	callback := func() {
		if ctx.Err() == nil {
			fn()
		}
	}
	for {
		space, err := a.enqueue(ctx, callback)
		if err != nil || space == nil {
			return err
		}
		select {
		case <-a.done:
			return errAppClosed
		case <-ctx.Done():
			return ctx.Err()
		case <-space:
		}
	}
}

// enqueue returns a notification channel if the full queue cannot accept work yet.
func (a *App) enqueue(ctx context.Context, fn func()) (<-chan struct{}, error) {
	a.dispatchMu.Lock()
	defer a.dispatchMu.Unlock()
	select {
	case <-a.done:
		return nil, errAppClosed
	default:
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(a.pending) == cap(a.pending) {
		return a.space, nil
	}
	a.pending = append(a.pending, fn)
	if len(a.pending) == 1 && a.wake != nil {
		a.wake()
	}
	return nil, nil
}

func (a *App) takePending(wake func()) []func() {
	a.dispatchMu.Lock()
	defer a.dispatchMu.Unlock()
	select {
	case <-a.done:
		return nil
	default:
	}
	// GoGPU initializes its redraw invalidator before the first update.
	a.wake = wake
	batch := append([]func(){}, a.pending...)
	if len(a.pending) == cap(a.pending) {
		close(a.space)
		a.space = make(chan struct{})
	}
	clear(a.pending)
	a.pending = a.pending[:0]
	return batch
}

func (a *App) stopDispatch() {
	a.dispatchMu.Lock()
	defer a.dispatchMu.Unlock()
	select {
	case <-a.done:
		return
	default:
		close(a.done)
		clear(a.pending)
		a.pending = nil
		a.wake = nil
	}
}

// Run runs the application on the calling thread. Call it from main once.
func (a *App) Run() error {
	if !a.started.CompareAndSwap(false, true) {
		return errors.New("application can only run once")
	}
	defer a.stopDispatch()
	defer a.keys.reset()
	host := a.backend()
	a.syncAppearanceWatch()
	defer a.cancelAppearanceWatch()
	return desktop.Run(host, a.ui)
}

// SetRoot mounts the root widget on the UI thread.
func (a *App) SetRoot(root widget.Widget) {
	a.backend()
	ctx := a.ui.Window().Context()
	if focused := ctx.FocusedWidget(); focused != nil {
		ctx.ReleaseFocus(focused)
	}
	a.ui.SetRoot(root)
}

// SetTheme changes the window palette on the UI thread.
func (a *App) SetTheme(palette *theme.Theme) {
	a.backend()
	a.ui.SetTheme(palette)
}

// Appearance returns the current GoYUI style for this window.
func (a *App) Appearance() AppearanceSnapshot {
	style, _ := a.resolvedStyle()
	return (AppearanceContext{style: style}).Snapshot()
}

// Context returns the window context for focus, overlays and invalidation.
func (a *App) Context() widget.Context {
	a.backend()
	return a.ui.Window().Context()
}

// OnResize installs a callback for logical window resize events.
func (a *App) OnResize(fn func(width, height int)) { a.backend().OnResize(fn) }

// OnCloseRequest installs a pre-run handler that returns whether the window may close.
func (a *App) OnCloseRequest(fn func() bool) {
	a.closeRequest = fn
}

// Close requests a native window close.
func (a *App) Close() {
	if host := a.host.Load(); host != nil {
		host.Close()
	}
}
