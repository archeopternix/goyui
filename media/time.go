package media

import (
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"

	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io"
	"math"
	"math/bits"
	"time"

	"github.com/gogpu/ui/widget"
)

// TimeRange is an inclusive range of offsets from the start of media.
type TimeRange struct{ Start, End time.Duration }

// Timeline provides approximate scrubbing and exact duration entry. Selection
// bounds and seek positions use Go durations measured from the start of media.
func Timeline(duration yui.ReadonlyValue[time.Duration], position yui.Value[time.Duration], selection yui.Value[TimeRange],
	onSeek func(time.Duration), onSelect func(TimeRange)) yui.Component {
	fraction := yui.NewValue(float32(0))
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
	scrub := yui.Slider("Timeline position", 0, 1, .001, fraction, func(part float32) { seek(durationAt(duration.Get(), part)) })
	editor := yui.TypedTextField("Position", position, time.Duration.String, parse, onSeek)
	elements := []yui.Component{
		yui.TextFunc(func() string { return position.Get().String() + " / " + max(0, duration.Get()).String() }, yui.Observe(position), yui.Observe(duration)),
		scrub, editor,
	}
	if selection != nil {
		start, end := yui.NewValue(selection.Get().Start), yui.NewValue(selection.Get().End)
		startField := yui.TypedTextField("Selection start", start, time.Duration.String, parse, nil)
		endField := yui.TypedTextField("Selection end", end, time.Duration.String, parse, nil)
		status := yui.NewValue("")
		rangeEditor := yui.Column().Gap(5).Children(yui.Grid(2).Gap(8).Children(startField, endField),
			yui.Button("Select range").Secondary().Small().OnClick(func() {
				for _, field := range []*yui.TextFieldBuilder{startField, endField} {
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
			}), yui.BoundLabel(status))
		elements = append(elements, widgetutil.Watch(rangeEditor, selection, func(next TimeRange) { start.Set(next.Start); end.Set(next.End) }))
	}
	sync := func() {
		total := duration.Get()
		ratio := float32(0)
		if total > 0 {
			ratio = float32(float64(position.Get()) / float64(total))
		}
		fraction.Set(cleanFloat(ratio, 0, 1))
	}
	return widgetutil.Watch(widgetutil.Watch(yui.Column().Gap(8).Children(elements...), duration, func(time.Duration) { sync() }),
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
func AudioWaveform(label string, peaks yui.ReadonlyValue[[]WaveformPeak], duration yui.ReadonlyValue[time.Duration],
	position yui.Value[time.Duration], selection yui.Value[TimeRange], onSeek func(time.Duration), onSelect func(TimeRange)) yui.Component {
	view := mediaPlot(label, 135, []rasterBinding{watchRaster(peaks)}, func(w, h int, colors plotColors) *image.RGBA {
		data := peaks.Get()
		canvas := plotBackground(w, h, colors.surface)
		ink := image.NewUniform(colors.accent)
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
			draw.Draw(canvas, image.Rect(x, top, x+1, max(top+1, bottom+1)), ink, image.Point{}, draw.Src)
		}
		return canvas
	})
	return yui.Column().Gap(8).Children(yui.Text(label).Bold(), view, Timeline(duration, position, selection, onSeek, onSelect))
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
	State() yui.ReadonlyValue[MediaState]
	Play(context.Context) error
	Pause(context.Context) error
	Seek(context.Context, time.Duration) error
}

// AudioPlayer controls a host-owned audio transport.
func AudioPlayer(a *yui.App, ctx context.Context, label string, transport MediaTransport) yui.Component {
	return mediaPlayer(a, ctx, label, transport, false)
}

// VideoPlayer controls a host-owned video transport and displays decoded frames.
func VideoPlayer(a *yui.App, ctx context.Context, label string, transport MediaTransport) yui.Component {
	return mediaPlayer(a, ctx, label, transport, true)
}

func mediaPlayer(a *yui.App, ctx context.Context, label string, transport MediaTransport, video bool) yui.Component {
	if transport == nil {
		return yui.Text("Playback transport unavailable")
	}
	current := transport.State()
	if current == nil {
		return yui.Text("Playback state unavailable")
	}
	status := yui.NewValue("")
	busy := yui.NewValue(false)
	ready := yui.NewValue(false)
	target := yui.NewValue(time.Duration(0))
	seekField := yui.TypedTextField("Seek to", target, time.Duration.String, func(text string) (time.Duration, error) {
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
	content := []yui.Component{yui.Text(label).Bold()}
	if video {
		content = append(content, mediaRaster(label, 340, []rasterBinding{watchRaster(current)}, func(w, h int) *image.RGBA {
			frame := current.Get().Frame
			if frame == nil {
				return nil
			}
			return fitRaster(frame, frame.Bounds(), w, h)
		}))
	}
	progress := yui.MapValue(current, func(s MediaState) float64 {
		if s.Duration <= 0 {
			return 0
		}
		return math.Max(0, math.Min(1, float64(s.Position)/float64(s.Duration)))
	})
	content = append(content, yui.ProgressBar(progress), yui.TextFunc(func() string {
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
	}, yui.Observe(current)), yui.Row().Gap(8).Children(yui.Button("Play").Primary().EnabledWhen(ready).OnClick(func() { run(transport.Play) }),
		yui.Button("Pause").Secondary().EnabledWhen(ready).OnClick(func() { run(transport.Pause) })),
		seekField, yui.Button("Seek").Secondary().EnabledWhen(ready).OnClick(func() {
			if err := seekField.ValidationError(); err != nil {
				status.Set(err.Error())
				return
			}
			position := target.Get()
			run(func(ctx context.Context) error { return transport.Seek(ctx, position) })
		}), yui.BoundLabel(status))
	return widgetutil.OnMount(yui.Column().Gap(8).Children(content...), func(widget.Context) func() {
		var cancel context.CancelFunc
		lifetime, cancel = context.WithCancel(ctx)
		busy.Set(false)
		ready.Set(lifetime.Err() == nil)
		return cancel
	})
}
