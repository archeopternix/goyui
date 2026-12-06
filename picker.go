package yui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/dnd"
	"github.com/gogpu/ui/geometry"
)

// PathPicker binds a single native file or directory selection to a string.
type PathPicker struct {
	app        *App
	label      string
	value      Value[string]
	extensions []string
	directory  bool
}

// FilePicker creates a picker with optional extensions such as ".txt" or "md".
func FilePicker(app *App, label string, value Value[string], extensions ...string) *PathPicker {
	p := &PathPicker{app: app, label: label, value: value}
	for _, extension := range extensions {
		ext := strings.ToLower(strings.TrimLeft(strings.TrimSpace(extension), "*."))
		if ext != "" {
			p.extensions = append(p.extensions, "."+ext)
		}
	}
	return p
}

// DirectoryPicker creates a native directory picker.
func DirectoryPicker(app *App, label string, value Value[string]) *PathPicker {
	return &PathPicker{app: app, label: label, value: value, directory: true}
}

// Button creates the picker control. Errors are displayed in a dismissible dialog.
func (p *PathPicker) Button() *ButtonBuilder {
	return Button(p.label).OnClick(func() { p.app.ShowError(p.label, p.Choose()) })
}

// Choose opens the picker on the UI thread. Cancelling leaves the binding intact.
func (p *PathPicker) Choose() error {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return fmt.Errorf("native file selection is unavailable on %s", runtime.GOOS)
	}
	options := gogpu.FileDialogOptions{
		Title: p.label, Directory: p.directory, InitialDirectory: p.initialDirectory(),
	}
	if len(p.extensions) != 0 {
		filter := gogpu.FileTypeFilter{Name: "Supported files"}
		for _, ext := range p.extensions {
			filter.Extensions = append(filter.Extensions, "*"+ext)
		}
		options.Filters = []gogpu.FileTypeFilter{filter}
	}
	paths, err := p.app.backend().ShowOpenFileDialog(options)
	if err != nil {
		return fmt.Errorf("open native picker: %w", err)
	}
	if len(paths) == 0 {
		return nil
	}
	return p.Select(paths[0])
}

func (p *PathPicker) initialDirectory() string {
	if p.value != nil {
		if path := p.value.Get(); path != "" {
			if !p.directory {
				path = filepath.Dir(path)
			}
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				return path
			}
		}
	}
	// Some Windows profiles have no Desktop folder for the picker to start in.
	path, _ := os.Getwd()
	return path
}

// Select validates and binds a path on the UI thread.
func (p *PathPicker) Select(path string) error {
	if p.value == nil {
		return errors.New("picker has no path binding")
	}
	if len(p.extensions) != 0 {
		name := strings.ToLower(filepath.Base(path))
		match := false
		for _, ext := range p.extensions {
			match = match || strings.HasSuffix(name, ext)
		}
		if !match {
			return fmt.Errorf("expected a file with one of these extensions: %s", strings.Join(p.extensions, ", "))
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspect selected path: %w", err)
	}
	if p.directory && !info.IsDir() {
		return errors.New("select a directory")
	}
	if !p.directory && !info.Mode().IsRegular() {
		return errors.New("select a regular file")
	}
	p.value.Set(path)
	return nil
}

// AcceptWindowDrops enables single-path drops anywhere in the window. Call it
// before RunWindow and call the returned unregister function after it returns.
// The optional enabled predicate runs on the UI thread.
func (p *PathPicker) AcceptWindowDrops(enabled func() bool) func() {
	p.app.backend()
	manager := p.app.ui.Window().DndManager()
	target := &pathDrop{picker: p, enabled: enabled}
	manager.RegisterTarget(target, geometry.NewRect(0, 0, geometry.Infinity, geometry.Infinity))
	return func() { manager.UnregisterTarget(target) }
}

type pathDrop struct {
	picker  *PathPicker
	enabled func() bool
}

func (*pathDrop) CanAccept(data dnd.DragData) bool                     { return data.Kind == dnd.KindFile }
func (*pathDrop) DragEnter(dnd.DragData)                               {}
func (*pathDrop) DragLeave()                                           {}
func (*pathDrop) DragOver(dnd.DragData, geometry.Point) dnd.DropEffect { return dnd.DropCopy }

func (t *pathDrop) Drop(data dnd.DragData, _ geometry.Point) bool {
	payload, ok := data.Payload.(dnd.FilePayload)
	if !ok || len(payload.Paths) == 0 {
		return false
	}
	p := t.picker
	path, count := payload.Paths[0], len(payload.Paths)
	// The DnD manager holds its lock while invoking Drop.
	space, err := p.app.enqueue(context.Background(), func() {
		if t.enabled != nil && !t.enabled() {
			return
		}
		if count != 1 {
			p.app.ShowError(p.label, errors.New("drop one path at a time"))
			return
		}
		p.app.ShowError(p.label, p.Select(path))
	})
	return space == nil && err == nil
}
