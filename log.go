package yui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

const (
	logPageBytes = 2048
	logCopyLimit = 4 << 20
)

const (
	logPreview = -2
	logTail    = -1
)

// LogViewer displays the five latest lines and lets users browse and copy
// bounded pages or copy a whole log up to 4 MiB. Place it in a Scroll layout
// when the viewport is limited.
// The caller owns the file and must keep it open while mounted.
// Open the file for both reading and writing, with writes appended at the end.
func LogViewer(app *App, file *os.File) Component {
	return LogViewerWithState(app, file, nil)
}

// LogViewState holds the open and paging state of one log viewer.
// The zero value starts with the five-line preview.
type LogViewState struct {
	request atomic.Pointer[int64]
}

// LogViewerWithState preserves a viewer's navigation when its component is rebuilt.
// Use a state with only one mounted viewer at a time.
func LogViewerWithState(app *App, file *os.File, state *LogViewState) Component {
	return nativeFactory(func(p painters) widget.Widget {
		viewState := state
		if viewState == nil {
			viewState = &LogViewState{}
		}
		initial := int64(logPreview)
		viewState.request.CompareAndSwap(nil, &initial)
		v := &logViewer{app: app, file: file, body: Slot(nil), label: NewValue(""), request: &viewState.request}
		if registerCodeFont() == nil {
			v.font = p.current().tokens.Monospace
		}
		action := func(label string, click func()) widget.Widget {
			return buttonSpec{text: label, onClick: click}.nativeWidget(p, nil)
		}
		openLabel := NewValue("Open log")
		if *v.request.Load() != logPreview {
			openLabel.Set("Close log")
		}
		open := button.New(button.TextSignal(openLabel), button.PainterOpt(controlPainter{p}), button.OnClick(func() {
			if *v.request.Load() == logPreview {
				v.selectPage(logTail)
				openLabel.Set("Close log")
			} else {
				v.selectPage(logPreview)
				openLabel.Set("Open log")
			}
		}))
		v.controls = Slot(nil)
		v.navigation = func() widget.Widget {
			return primitives.HBox(
				action("Previous", func() { v.selectPage(max(0, v.current.index-1)) }),
				action("Next", func() { v.selectPage(min(v.current.last, v.current.index+1)) }),
				action("Live tail", func() { v.selectPage(logTail) }),
				action("Copy page", func() { app.ShowError("Copy log page", app.CopyText(v.current.text)) }),
				action("Copy all", func() {
					select {
					case v.copyAll <- struct{}{}:
					default:
					}
				}),
			).Gap(8)
		}
		v.Pane = Slot(primitives.VBox(
			primitives.HBox(open),
			v.controls, primitives.Text("").ContentSignal(v.label), v.body,
		).Gap(6).CrossAlign(primitives.CrossAxisStretch))
		return v
	})
}

type logViewer struct {
	*Pane
	app        *App
	file       *os.File
	font       string
	body       *Pane
	controls   *Pane
	label      Value[string]
	navigation func() widget.Widget
	copyAll    chan struct{}
	request    *atomic.Pointer[int64]
	cancel     context.CancelFunc
	current    logPage
}

func (v *logViewer) selectPage(index int64) { v.request.Store(&index) }

func (v *logViewer) Mount(ui widget.Context) {
	v.Pane.Mount(ui)
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel = cancel
	v.copyAll = make(chan struct{}, 1)
	go v.watch(ctx, v.copyAll)
}

func (v *logViewer) Unmount() {
	v.cancel()
	v.copyAll = nil
	v.Pane.Unmount()
}

func (v *logViewer) watch(ctx context.Context, copyAll <-chan struct{}) {
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	var previous logPage
	var lastError string
	var lastRequest *int64
	for {
		request := v.request.Load()
		page, err := readLogPage(ctx, v.file, *request)
		message := ""
		if err != nil {
			message = err.Error()
		}
		if page != previous || message != lastError || request != lastRequest {
			if err := v.app.Post(ctx, func() {
				if v.request.Load() == request {
					v.show(*request, page, message)
				}
			}); err != nil {
				return
			}
			previous, lastError, lastRequest = page, message, request
		}
		select {
		case <-ctx.Done():
			return
		case <-v.app.done:
			return
		case <-copyAll:
			v.copyLog(ctx)
		case <-ticker.C:
		}
	}
}

func (v *logViewer) copyLog(ctx context.Context) {
	request := v.request.Load()
	if *request == logPreview || ctx.Err() != nil {
		return
	}
	text, err := readWholeLog(v.file)
	_ = v.app.Post(ctx, func() {
		if *v.request.Load() == logPreview {
			return
		}
		if err == nil {
			err = v.app.CopyText(text)
		}
		v.app.ShowError("Copy log", err)
	})
}

func readWholeLog(file *os.File) (string, error) {
	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("inspect log: %w", err)
	}
	size := info.Size()
	if size > logCopyLimit {
		return "", errors.New("the log exceeds 4 MiB; use Copy page to copy a section")
	}
	buf := make([]byte, size)
	if _, err := file.ReadAt(buf, 0); err != nil {
		return "", fmt.Errorf("read log snapshot: %w", err)
	}
	return strings.ToValidUTF8(string(buf), "�"), nil
}

func (v *logViewer) show(request int64, page logPage, message string) {
	open := len(v.controls.Children()) > 0
	switch {
	case request == logPreview && open:
		v.controls.Replace(nil)
	case request != logPreview && !open:
		v.controls.Replace(v.navigation())
	}
	v.current = page
	switch {
	case message != "":
	case request == logPreview:
		message = "Latest log entries"
	default:
		message = fmt.Sprintf("Page %d of %d", page.index+1, page.last+1)
	}
	v.label.Set(message)
	text := strings.TrimSuffix(page.text, "\n")
	var rows []widget.Widget
	for line := range strings.SplitSeq(text, "\n") {
		rows = append(rows, primitives.Text(strings.TrimSuffix(line, "\r")).FontFamily(v.font).MaxLines(2).Ellipsis())
	}
	v.body.Replace(primitives.VBox(rows...).Gap(2).CrossAlign(primitives.CrossAxisStretch))
}

type logPage struct {
	index, last int64
	text        string
}

func readLogPage(ctx context.Context, file *os.File, request int64) (logPage, error) {
	if err := ctx.Err(); err != nil {
		return logPage{}, err
	}
	info, err := file.Stat()
	if err != nil {
		return logPage{}, fmt.Errorf("inspect log: %w", err)
	}
	size := info.Size()
	if size == 0 {
		return logPage{}, nil
	}
	last := (size - 1) / logPageBytes
	index := min(request, last)
	if request < 0 {
		index = last
	}
	start, end := index*logPageBytes, min(size, (index+1)*logPageBytes)
	if request == logPreview {
		start = max(0, size-logPageBytes)
	}
	// Both neighbors need the same boundary, including the byte before a
	// potential LF so a Windows line break stays on one page.
	readStart := max(0, start-1)
	buf := make([]byte, min(size, end+utf8.UTFMax-1)-readStart)
	n, err := file.ReadAt(buf, readStart)
	if err != nil && !errors.Is(err, io.EOF) {
		return logPage{}, fmt.Errorf("read log: %w", err)
	}
	buf = buf[:n]
	boundary := func(i int) int {
		if i > 0 && i < n && buf[i-1] == '\r' && buf[i] == '\n' {
			return i + 1
		}
		for limit := min(len(buf), i+utf8.UTFMax-1); i < limit && !utf8.RuneStart(buf[i]); i++ {
		}
		return i
	}
	text := strings.ToValidUTF8(string(buf[boundary(min(n, int(start-readStart))):boundary(min(n, int(end-readStart)))]), "�")
	if request == logPreview {
		lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		if len(lines) > 5 {
			text = strings.Join(lines[len(lines)-5:], "\n")
		} else if start > 0 {
			text = "… " + text
		}
	}
	return logPage{index: index, last: last, text: text}, nil
}
