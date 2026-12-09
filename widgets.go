package yui

import (
	"errors"
	"strings"

	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

func (f nativeFactory) Build() (Node, error) { return Node{Spec: f}, nil }

// Label displays static text.
func Label(text string) Component {
	return Text(text)
}

// BoundLabel displays the current value of a text signal.
func BoundLabel(text state.ReadonlySignal[string]) Component {
	if text == nil {
		return Text("")
	}
	return TextFunc(text.Get, Observe(text))
}

type signalLabel[T any] struct {
	*primitives.TextWidget
	signal state.ReadonlySignal[T]
}

func (l *signalLabel[T]) Mount(ctx widget.Context) {
	if scheduler := ctx.Scheduler(); scheduler != nil {
		l.AddBinding(state.BindToSchedulerLayout(l.signal, l, scheduler))
	}
}

// Checkbox displays a labeled toggle with a two-way binding.
func Checkbox(label string, checked Value[bool]) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return checkbox.New(checkbox.Label(label), checkbox.CheckedSignal(checked), checkbox.PainterOpt(controlPainter{p}))
	})
}

// Dropdown binds a selection index to a fixed set of item labels.
func Dropdown(placeholder string, items []string, selected Value[int]) Component {
	return DropdownWith(placeholder, "", items, selected, nil)
}

// ProgressBar displays a normalized read-only value in the range [0, 1].
func ProgressBar(value state.ReadonlySignal[float64]) Component {
	return ProgressBarWithLabel(value, true)
}

// ProgressBarWithLabel controls whether the bar displays its own percentage.
func ProgressBarWithLabel(value state.ReadonlySignal[float64], showLabel bool) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return progressbar.New(progressbar.ValueReadonlySignal(value), progressbar.ShowLabel(showLabel),
			progressbar.PainterOpt(controlPainter{p}))
	})
}

// Separator draws a horizontal divider that uses the window's theme.
func Separator() Component {
	return nativeFactory(func(p painters) widget.Widget {
		return newThemedBox(primitives.Box().Height(1), p, func(box *primitives.BoxWidget, style AppearanceSnapshot) {
			box.Background(style.Divider)
		})
	})
}

// StatusBar displays an application status message below a horizontal divider.
func StatusBar(message state.ReadonlySignal[string]) Component {
	return Column().Gap(4).Children(Separator(), BoundLabel(message))
}

// ShowError opens a dismissible error dialog on the UI thread.
func (a *App) ShowError(title string, err error) {
	if err != nil {
		options := []dialog.Option{dialog.Title(title), dialog.Content(primitives.Text(err.Error())),
			dialog.Actions(dialog.Action{Label: "OK", Default: true})}
		if style, styleErr := a.resolvedStyle(); styleErr == nil {
			options = append(options, dialog.PainterOpt(controlPainter{style}))
		}
		dialog.New(options...).Show(a.Context())
	}
}

// CopyText writes text to the native clipboard on the UI thread.
func (a *App) CopyText(text string) error {
	if strings.ContainsRune(text, 0) {
		return errors.New("clipboard text contains a NUL character")
	}
	return a.backend().ClipboardWrite(text)
}
