package yui

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"math/bits"
	"time"

	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// TimeRange is an inclusive range of offsets from the start of media.
type TimeRange struct{ Start, End time.Duration }

// Timeline provides approximate scrubbing and exact duration entry. Selection
// bounds and seek positions use Go durations measured from the start of media.
func Timeline(duration state.ReadonlySignal[time.Duration], position Value[time.Duration], selection Value[TimeRange],
	onSeek func(time.Duration), onSelect func(TimeRange)) Component {
	fraction := NewValue(float32(0))
	seek := func(to time.Duration) {
		position.Set(to)
		if onSeek != nil {
			onSeek(to)
		}
	}
	limits := func(n time.Duration) error {
		if n < 0 || n > duration.Get() {
			return errors.New("enter an offset inside the media duration")
		}
		return nil
	}
	parse := func(text string) (time.Duration, error) {
		n, err := time.ParseDuration(text)
		if err != nil {
			return 0, errors.New("use a duration such as 1m3s or 250ms")
		}
		return n, limits(n)
	}
	scrub := Slider("Timeline position", 0, 1, .001, fraction, func(part float32) { seek(durationAt(duration.Get(), part)) })
	editor := typedField("Position", position, time.Duration.String, parse, onSeek)
	elements := []Component{
		TextFunc(func() string { return position.Get().String() + " / " + max(0, duration.Get()).String() }, Observe(position), Observe(duration)),
		scrub, editor,
	}
	if selection != nil {
		start, end := NewValue(selection.Get().Start), NewValue(selection.Get().End)
		startField := typedField("Selection start", start, time.Duration.String, parse, nil)
		endField := typedField("Selection end", end, time.Duration.String, parse, nil)
		status := NewValue("")
		rangeEditor := Column().Gap(5).Children(Grid(2).Gap(8).Children(startField, endField),
			Button("Select range").Secondary().Small().OnClick(func() {
				for _, field := range []*TextFieldBuilder{startField, endField} {
					if err := field.ValidationError(); err != nil {
						status.Set(err.Error())
						return
					}
				}
				from, to := start.Get(), end.Get()
				if from > to {
					status.Set("Selection start must be on or before its end")
					return
				}
				next := TimeRange{from, to}
				selection.Set(next)
				status.Set("")
				if onSelect != nil {
					onSelect(next)
				}
			}), BoundLabel(status))
		elements = append(elements, observeComponent(rangeEditor, selection, func(next TimeRange) { start.Set(next.Start); end.Set(next.End) }))
	}
	sync := func() {
		total := duration.Get()
		ratio := float32(0)
		if total > 0 {
			ratio = float32(float64(position.Get()) / float64(total))
		}
		fraction.Set(cleanFloat(ratio, 0, 1))
	}
	return observeComponent(observeComponent(Column().Gap(8).Children(elements...), duration, func(time.Duration) { sync() }),
		position, func(time.Duration) { sync() })
}

func durationAt(total time.Duration, fraction float32) time.Duration {
	if total <= 0 || fraction <= 0 {
		return 0
	}
	if fraction >= 1 {
		return total
	}
	return time.Duration(float64(total) * float64(fraction))
}

// WaveformPeak stores normalized minimum and maximum amplitudes for a time bin.
type WaveformPeak struct{ Min, Max float32 }

// ReadWaveform downsamples signed 16-bit little-endian mono PCM without
// retaining the full input. samples specifies the number of frames to read.
func ReadWaveform(ctx context.Context, r io.Reader, samples int64, bins int) ([]WaveformPeak, error) {
	if samples < 1 || bins < 1 || bins > 4096 {
		return nil, errors.New("expected a positive sample count and 1 to 4096 bins")
	}
	bins = int(min(int64(bins), samples))
	peaks := make([]WaveformPeak, bins)
	for i := range peaks {
		peaks[i] = WaveformPeak{Min: 1, Max: -1}
	}
	var buffer [8192]byte
	for read := int64(0); read < samples; {
		count := int(min(samples-read, int64(len(buffer)/2)))
		if _, err := io.ReadFull(mediaReader{ctx, r}, buffer[:count*2]); err != nil {
			return nil, fmt.Errorf("read PCM: %w", err)
		}
		for offset := 0; offset < count; offset++ {
			hi, lo := bits.Mul64(uint64(read+int64(offset)), uint64(bins))
			bin, _ := bits.Div64(hi, lo, uint64(samples))
			n := float32(int16(binary.LittleEndian.Uint16(buffer[offset*2:]))) / 32768
			peaks[bin].Min = min(peaks[bin].Min, n)
			peaks[bin].Max = max(peaks[bin].Max, n)
		}
		read += int64(count)
	}
	return peaks, nil
}

// AudioWaveform displays downsampled peaks alongside seek and range controls.
func AudioWaveform(label string, peaks state.ReadonlySignal[[]WaveformPeak], duration state.ReadonlySignal[time.Duration],
	position Value[time.Duration], selection Value[TimeRange], onSeek func(time.Duration), onSelect func(TimeRange)) Component {
	view := mediaRaster(label, 135, []rasterBinding{watchRaster(peaks)}, func(w, h int) *image.RGBA {
		data := peaks.Get()
		canvas := plotBackground(w, h)
		for x := 0; x < w && len(data) > 0; x++ {
			from := int(float64(x) * float64(len(data)) / float64(w))
			to := max(from+1, int(float64(x+1)*float64(len(data))/float64(w)))
			lo, hi := float32(1), float32(-1)
			for _, p := range data[from:min(to, len(data))] {
				lo = min(lo, p.Min)
				hi = max(hi, p.Max)
			}
			top := int(float32(h-1) * (1 - cleanFloat(hi, -1, 1)) / 2)
			bottom := int(float32(h-1) * (1 - cleanFloat(lo, -1, 1)) / 2)
			plotBar(canvas, x, top, x+1, max(top+1, bottom+1))
		}
		return canvas
	})
	return Column().Gap(8).Children(Text(label).Bold(), view, Timeline(duration, position, selection, onSeek, onSelect))
}

// MediaState describes the position and output of a host playback engine.
// For video, Frame is the latest decoded image. Publish new immutable frames.
type MediaState struct {
	Position, Duration time.Duration
	Playing, Ended     bool
	Frame              image.Image
	Err                error
}

// MediaTransport connects GoYUI to a host-owned decoder and output device.
// Play, Pause and Seek run on workers. State updates should be posted to the
// app's UI thread. The host owns transport cleanup and end-of-stream detection.
type MediaTransport interface {
	State() ReadonlyValue[MediaState]
	Play(context.Context) error
	Pause(context.Context) error
	Seek(context.Context, time.Duration) error
}

// AudioPlayer controls a host-owned audio transport.
func (a *App) AudioPlayer(ctx context.Context, label string, transport MediaTransport) Component {
	return a.mediaPlayer(ctx, label, transport, false)
}

// VideoPlayer controls a host-owned video transport and displays decoded frames.
func (a *App) VideoPlayer(ctx context.Context, label string, transport MediaTransport) Component {
	return a.mediaPlayer(ctx, label, transport, true)
}

func (a *App) mediaPlayer(ctx context.Context, label string, transport MediaTransport, video bool) Component {
	if transport == nil {
		return Text("Playback transport unavailable")
	}
	current := transport.State()
	if current == nil {
		return Text("Playback state unavailable")
	}
	status := NewValue("")
	busy := NewValue(false)
	ready := NewValue(false)
	target := NewValue(time.Duration(0))
	seekField := typedField("Seek to", target, time.Duration.String, func(text string) (time.Duration, error) {
		n, err := time.ParseDuration(text)
		if err != nil || n < 0 || n > current.Get().Duration {
			return 0, errors.New("enter a valid offset within the media duration")
		}
		return n, nil
	}, nil)
	var lifetime context.Context
	run := func(action func(context.Context) error) {
		if lifetime == nil || busy.Get() {
			return
		}
		busy.Set(true)
		ready.Set(false)
		status.Set("")
		request := lifetime
		go func() {
			err := action(request)
			_ = a.Post(request, func() {
				busy.Set(false)
				ready.Set(true)
				if err != nil {
					status.Set(err.Error())
				}
			})
		}()
	}
	content := []Component{Text(label).Bold()}
	if video {
		content = append(content, mediaRaster(label, 340, []rasterBinding{watchRaster(current)}, func(w, h int) *image.RGBA {
			frame := current.Get().Frame
			if frame == nil {
				return nil
			}
			return fitRaster(frame, frame.Bounds(), w, h)
		}))
	}
	progress := mappedSignal[MediaState, float64]{current, func(s MediaState) float64 {
		if s.Duration <= 0 {
			return 0
		}
		return math.Max(0, math.Min(1, float64(s.Position)/float64(s.Duration)))
	}}
	content = append(content, ProgressBar(progress), TextFunc(func() string {
		playing := current.Get()
		message := "Paused"
		if playing.Playing {
			message = "Playing"
		}
		if playing.Ended {
			message = "Ended"
		}
		if playing.Err != nil {
			return playing.Err.Error()
		}
		return message + " · " + playing.Position.String() + " / " + playing.Duration.String()
	}, Observe(current)), Row().Gap(8).Children(Button("Play").Primary().EnabledWhen(ready).OnClick(func() { run(transport.Play) }),
		Button("Pause").Secondary().EnabledWhen(ready).OnClick(func() { run(transport.Pause) })),
		seekField, Button("Seek").Secondary().EnabledWhen(ready).OnClick(func() {
			if err := seekField.ValidationError(); err != nil {
				status.Set(err.Error())
				return
			}
			position := target.Get()
			run(func(ctx context.Context) error { return transport.Seek(ctx, position) })
		}), BoundLabel(status))
	return composition{[]Component{Column().Gap(8).Children(content...)}, func(_ painters, children []widget.Widget) widget.Widget {
		return &mountedPane{Pane: Slot(children[0]), watch: func(_ *Pane, _ widget.Context) widget.Unbinder {
			var cancel context.CancelFunc
			lifetime, cancel = context.WithCancel(ctx)
			busy.Set(false)
			ready.Set(lifetime.Err() == nil)
			return unsubscribeBinding(cancel)
		}}
	}}
}
