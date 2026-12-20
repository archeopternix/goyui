// Run with go run ./examples/interaction.
package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"time"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

func pattern(reverse bool) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 960, 540))
	for p := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			a, b := uint8(x*255/960), uint8(p*255/540)
			if reverse {
				a, b = 255-a, 255-b
			}
			img.SetRGBA(x, p, color.RGBA{a, b, uint8(60 + 120*((p/60+x/60)%2)), 255})
		}
	}
	return img
}

func main() {
	left, right := pattern(false), pattern(true)
	source, compare := yui.NewValue(left), yui.NewValue(right)
	view := yui.NewValue(media.ViewportState{})
	split := yui.NewValue(float32(.5))
	enabled := yui.NewValue(true)
	status := yui.NewValue("Click a pixel to inspect its coordinates")
	reset := float32(.5)
	held := false
	refresh := func() {
		if enabled.Get() && !held {
			compare.Set(right)
		} else {
			compare.Set(nil)
		}
	}
	toggle := yui.Button("Compare").Icon(right).Style(yui.ButtonStyle{IconOnly: true, FullColor: true}).Toggle(enabled).OnClick(refresh)
	fit := func() { view.Set(media.ViewportState{}) }
	app := yui.New(yui.WithShortcuts(yui.Shortcut{Key: "Space", Press: func() { held = true; refresh() }, Release: func() { held = false; refresh() }}))
	err := app.RunWindow(yui.Window("Image comparison").Size(820, 610).Padding(16).Gap(10).
		Shortcuts(yui.Shortcut{Key: "F", Press: fit}).Children(
		yui.Row().Gap(8).Children(toggle,
			yui.Tooltip(yui.Button("Fit").OnClick(fit), "Fit image (F)", yui.TooltipOptions{Delay: 300 * time.Millisecond}),
			yui.Button("1:1").OnClick(func() { view.Set(media.ViewportState{Zoom: 1}) }),
			yui.Text("Hold Space for the original")),
		media.ImageViewport(source, media.ViewportOptions{Label: "Test patterns", Height: 380, View: view, Compare: compare, Split: split,
			OnPick: func(p image.Point) { status.Set(fmt.Sprintf("Pixel (%d, %d)", p.X, p.Y)) }}),
		yui.TextFunc(status.Get, yui.Observe(status)),
		yui.Text("Divider position · Shift for fine adjustment · Alt-click to reset"),
		yui.SliderWithOptions("Divider", 0, 1, .01, split, yui.SliderOptions{Wheel: true, Reset: &reset, ThumbRadius: 7, TrackHeight: 5,
			Track: []yui.TrackStop{{At: 0, Color: yui.RGB(0x397ddd)}, {At: .5, Color: yui.RGB(0xdddddd)}, {At: 1, Color: yui.RGB(0xe09b35)}},
			OnEnd: func(n float32) { log.Printf("Divider at %.1f%%", 100*n) }}),
	))
	if err != nil {
		log.Fatal(err)
	}
}
