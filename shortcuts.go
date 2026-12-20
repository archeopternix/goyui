package yui

import (
	"strings"

	"github.com/gogpu/gpucontext"
	"github.com/gogpu/ui/a11y"
)

// Shortcut matches an exact modifier combination and a key name such as
// "Z", "Space" or "F5". Release also runs when the window loses focus.
type Shortcut struct {
	Key                     string
	Ctrl, Shift, Alt, Super bool
	InTextFields            bool
	Press, Release          func()
}

// Shortcuts adds window bindings. Later bindings take precedence.
func (w *WindowBuilder) Shortcuts(keys ...Shortcut) *WindowBuilder {
	w.shortcuts = append(w.shortcuts, keys...)
	return w
}

// WithShortcuts sets application defaults.
func WithShortcuts(keys ...Shortcut) Option {
	return func(a *App) { a.BindShortcuts(keys...) }
}

// BindShortcuts adds bindings on the UI thread, including for NewDesktop.
func (a *App) BindShortcuts(keys ...Shortcut) { a.keys.bindings = append(a.keys.bindings, keys...) }

type shortcutSet struct {
	bindings []Shortcut
	held     map[gpucontext.Key]func()
}

func (s *shortcutSet) down(e gpucontext.KeyEvent, editing bool) bool {
	if _, ok := s.held[e.Key]; ok {
		return true
	}
	for i := len(s.bindings) - 1; i >= 0; i-- {
		b := s.bindings[i]
		if editing && !b.InTextFields || !strings.EqualFold(b.Key, e.Key.String()) ||
			b.Ctrl != (e.Mods&gpucontext.ModControl != 0) || b.Shift != (e.Mods&gpucontext.ModShift != 0) ||
			b.Alt != (e.Mods&gpucontext.ModAlt != 0) || b.Super != (e.Mods&gpucontext.ModSuper != 0) {
			continue
		}
		if s.held == nil {
			s.held = make(map[gpucontext.Key]func())
		}
		s.held[e.Key] = b.Release
		if b.Press != nil {
			b.Press()
		}
		return true
	}
	return false
}
func (s *shortcutSet) up(k gpucontext.Key) bool {
	fn, ok := s.held[k]
	delete(s.held, k)
	if fn != nil {
		fn()
	}
	return ok
}
func (s *shortcutSet) reset() {
	for k := range s.held {
		s.up(k)
	}
}

func editingText(w any) bool {
	var role a11y.Role
	switch t := w.(type) {
	case interface{ AccessibleRole() a11y.Role }:
		role = t.AccessibleRole()
	case interface{ AccessibilityRole() a11y.Role }:
		role = t.AccessibilityRole()
	}
	return role == a11y.RoleTextField || role == a11y.RoleTextArea
}
func (e appearanceEvents) OnKeyPress(next func(gpucontext.KeyEvent)) {
	e.EventSource.OnKeyPress(func(k gpucontext.KeyEvent) {
		if !e.owner.keys.down(k, editingText(e.owner.ui.Window().Context().FocusedWidget())) {
			next(k)
		}
	})
}
func (e appearanceEvents) OnKeyRelease(next func(gpucontext.KeyEvent)) {
	e.EventSource.OnKeyRelease(func(k gpucontext.KeyEvent) {
		if !e.owner.keys.up(k.Key) {
			next(k)
		}
	})
}
