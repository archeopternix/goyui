// Command backend-probe checks the public GoGPU APIs needed by GoYUI Studio.
package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/dnd"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	const width, height = 720, 680
	window := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("GoYUI backend probe").
		WithSize(width, height).
		WithMinSize(560, 610))
	seed := widget.Hex(0x6750A4)
	light, dark := material3.New(seed).AsTheme(), material3.NewDark(seed).AsTheme()
	ui := app.New(
		app.WithWindowProvider(window),
		app.WithPlatformProvider(window),
		app.WithEventSource(window.EventSource()),
		app.WithTheme(light),
	)

	value := state.NewSignal("GoYUI Studio")
	jobStatus := state.NewSignal("Idle")
	pathsStatus := state.NewSignal("Choose a path or drop files anywhere in the window.")

	ctx, cancel := context.WithCancel(context.Background())
	var worker sync.WaitGroup
	defer func() {
		cancel()
		worker.Wait()
	}()

	// Only the window event loop changes cancelJob or writes the UI signals.
	var cancelJob context.CancelFunc
	results := make(chan string, 1)
	startJob := func() {
		if cancelJob != nil {
			return
		}
		jobCtx, stop := context.WithTimeout(ctx, 5*time.Second)
		cancelJob = stop
		jobStatus.Set("Running for up to 5 seconds. Try Cancel or close the window.")
		worker.Go(func() {
			<-jobCtx.Done()
			result := "Cancelled"
			if jobCtx.Err() == context.DeadlineExceeded {
				result = "Completed"
			}
			results <- result
			window.RequestRedraw()
		})
	}
	window.OnSurfaceAvailable(func() {
		window.PrimaryWindow().SetOnClose(func() bool {
			if cancelJob == nil {
				return true
			}
			log.Print("Close veto requested while the job cancels")
			cancelJob()
			return false
		})
	})
	window.OnUpdate(func(float64) {
		select {
		case result := <-results:
			cancelJob()
			cancelJob = nil
			jobStatus.Set(result)
			log.Printf("Async job: %s", result)
		default:
		}
	})

	pick := func(options gogpu.FileDialogOptions) {
		// The pinned Linux backend can fall back to external executables.
		if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
			pathsStatus.Set("Native picker unavailable in this probe on " + runtime.GOOS)
			return
		}
		paths, err := window.ShowOpenFileDialog(options)
		switch {
		case err != nil:
			pathsStatus.Set(options.Title + " failed")
			log.Printf("%s: %v", options.Title, err)
		case len(paths) == 0:
			pathsStatus.Set(options.Title + " cancelled")
			log.Printf("%s: cancelled", options.Title)
		default:
			pathsStatus.Set(options.Title + ": " + filepath.Base(paths[0]))
			log.Printf("%s: selected", options.Title)
		}
	}
	action := func(label string, click func()) *button.Widget {
		return button.New(button.TextOpt(label), button.OnClick(click))
	}
	ui.SetRoot(primitives.Box(
		primitives.Text("GoYUI backend probe").FontSize(24).Bold(),
		textfield.New(textfield.ValueSignal(value), textfield.A11yLabel("Probe text"), textfield.MaxLength(40)),
		primitives.TextFn(func() string { return "Bound value: " + value.Get() }),
		action("Set text from signal", func() { value.Set("Signal updated") }),
		action("Toggle light / dark", func() {
			if ui.Theme() == light {
				ui.SetTheme(dark)
				log.Print("Theme: dark")
			} else {
				ui.SetTheme(light)
				log.Print("Theme: light")
			}
		}),
		action("Choose file", func() {
			pick(gogpu.FileDialogOptions{
				Title:   "Choose file",
				Filters: []gogpu.FileTypeFilter{{Name: "Text files", Extensions: []string{"*.txt", "*.md"}}},
			})
		}),
		action("Choose directory", func() {
			pick(gogpu.FileDialogOptions{Title: "Choose directory", Directory: true})
		}),
		primitives.TextFn(pathsStatus.Get),
		action("Start async job", startJob),
		action("Cancel job", func() {
			if cancelJob != nil {
				cancelJob()
			}
		}),
		primitives.TextFn(jobStatus.Get),
	).Padding(24).Gap(8))

	target := &fileDropTarget{status: pathsStatus}
	manager := ui.Window().DndManager()
	manager.RegisterTarget(target, geometry.NewRect(0, 0, width, height))
	defer manager.UnregisterTarget(target)
	window.OnResize(func(w, h int) {
		manager.UpdateTargetBounds(target, geometry.NewRect(0, 0, float32(w), float32(h)))
	})

	if err := desktop.Run(window, ui); err != nil {
		return fmt.Errorf("run GoGPU desktop probe: %w", err)
	}
	return nil
}

type fileDropTarget struct {
	status state.Signal[string]
}

func (*fileDropTarget) CanAccept(data dnd.DragData) bool { return data.Kind == dnd.KindFile }
func (*fileDropTarget) DragEnter(dnd.DragData)           {}
func (*fileDropTarget) DragLeave()                       {}
func (*fileDropTarget) DragOver(dnd.DragData, geometry.Point) dnd.DropEffect {
	return dnd.DropCopy
}

func (t *fileDropTarget) Drop(data dnd.DragData, _ geometry.Point) bool {
	payload, ok := data.Payload.(dnd.FilePayload)
	if !ok || len(payload.Paths) == 0 {
		return false
	}
	t.status.Set(fmt.Sprintf("Dropped %d path(s). First: %s", len(payload.Paths), filepath.Base(payload.Paths[0])))
	log.Printf("Dropped %d path(s)", len(payload.Paths))
	return true
}
