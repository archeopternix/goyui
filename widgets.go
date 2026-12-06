package yui

import (
	"errors"
	"slices"
	"strings"

	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/progressbar"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

func (f nativeFactory) Build() (Node, error) { return Node{Spec: f}, nil }

// Label displays static text.
func Label(text string) Component {
	return Native(func() widget.Widget { return primitives.Text(text) })
}

// BoundLabel displays the current value of a text signal.
func BoundLabel(text state.ReadonlySignal[string]) Component {
	return Native(func() widget.Widget {
		if text == nil {
			return primitives.Text("")
		}
		return &signalLabel[string]{TextWidget: primitives.TextFn(text.Get), signal: text}
	})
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
		return checkbox.New(checkbox.Label(label), checkbox.CheckedSignal(checked), checkbox.PainterOpt(p.check))
	})
}

// Dropdown binds a selection index to a fixed set of item labels.
func Dropdown(placeholder string, items []string, selected Value[int]) Component {
	items = slices.Clone(items)
	return nativeFactory(func(p painters) widget.Widget {
		return dropdown.New(dropdown.Items(items...), dropdown.Placeholder(placeholder),
			dropdown.SelectedSignal(selected), dropdown.PainterOpt(p.selectItem))
	})
}

// ProgressBar displays a normalized read-only value in the range [0, 1].
func ProgressBar(value state.ReadonlySignal[float64]) Component {
	return ProgressBarWithLabel(value, true)
}

// ProgressBarWithLabel controls whether the bar displays its own percentage.
func ProgressBarWithLabel(value state.ReadonlySignal[float64], showLabel bool) Component {
	return nativeFactory(func(p painters) widget.Widget {
		return progressbar.New(progressbar.ValueReadonlySignal(value), progressbar.ShowLabel(showLabel),
			progressbar.PainterOpt(material3.ProgressBarPainter{Theme: p.material}))
	})
}

// Separator draws a horizontal divider that uses the window's theme.
func Separator() Component {
	return nativeFactory(func(p painters) widget.Widget {
		return primitives.Box().Height(1).Background(p.palette.Colors.Divider)
	})
}

// StatusBar displays an application status message below a horizontal divider.
func StatusBar(message state.ReadonlySignal[string]) Component {
	return Column().Gap(4).Children(Separator(), BoundLabel(message))
}

// ShowError opens a dismissible error dialog on the UI thread.
func (a *App) ShowError(title string, err error) {
	if err != nil {
		dialog.New(dialog.Title(title), dialog.Content(primitives.Text(err.Error())),
			dialog.Actions(dialog.Action{Label: "OK", Default: true})).Show(a.Context())
	}
}

// CopyText writes text to the native clipboard on the UI thread.
func (a *App) CopyText(text string) error {
	if strings.ContainsRune(text, 0) {
		return errors.New("clipboard text contains a NUL character")
	}
	return a.backend().ClipboardWrite(text)
}
