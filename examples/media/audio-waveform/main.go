package main

import (
	"log"
	"time"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func main() {
	app := yui.NewDesktop("Audio Waveform", 480, 360, 320, 240)
	peaks := yui.NewValue([]media.WaveformPeak{{Min: -0.5, Max: 0.5}, {Min: -0.8, Max: 0.9}})
	dur := yui.NewValue(time.Minute)
	pos := yui.NewValue(time.Duration(0))
	sel := yui.NewValue(media.TimeRange{})
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.AudioWaveform("Track", peaks.AsReadonly(), dur.AsReadonly(), pos, sel, func(d time.Duration) { log.Println(d) }, nil),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
