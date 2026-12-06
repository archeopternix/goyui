package showcase

import (
	"fmt"
	"math"
	"slices"
	"time"

	yui "github.com/archeopternix/goyui"
)

type chartDemo struct {
	studio           *studio
	points           yui.Value[[]float64]
	latest           yui.Value[float64]
	rate             yui.Value[int]
	status           yui.Value[string]
	spinner          *yui.Region
	timer            *time.Timer
	running          bool
	tick, generation int
}

func newChartDemo(s *studio) *chartDemo {
	return &chartDemo{studio: s, points: yui.NewValue[[]float64](nil), latest: yui.NewValue(float64(0)), rate: yui.NewValue(1), status: yui.NewValue("Paused")}
}
func (d *chartDemo) schedule() {
	generation := d.generation
	delay := []time.Duration{800, 350, 120}[d.rate.Get()] * time.Millisecond
	d.timer = time.AfterFunc(delay, func() {
		_ = d.studio.app.Post(d.studio.ctx, func() {
			if !d.running || generation != d.generation {
				return
			}
			d.tick++
			value := 50 + 35*math.Sin(float64(d.tick)*0.27) + 10*math.Sin(float64(d.tick)*0.9)
			points := d.points.Get()
			if len(points) >= 60 {
				points = points[1:]
			}
			d.points.Set(append(slices.Clone(points), value))
			d.latest.Set(value / 100)
			d.schedule()
		})
	})
}
func (d *chartDemo) pause() {
	d.running = false
	d.generation++
	if d.timer != nil {
		d.timer.Stop()
	}
	d.status.Set("Paused")
	d.refreshSpinner()
}
func (d *chartDemo) refreshSpinner() {
	if d.studio.page.Get() == chartsID && d.spinner != nil {
		d.studio.replace(d.spinner, yui.Indicator(32, d.latest, d.running))
	}
}
func (d *chartDemo) start() {
	if d.running {
		return
	}
	d.running = true
	d.status.Set("Running")
	d.refreshSpinner()
	d.schedule()
	d.studio.note("charts.feed", "start", "Synthetic series")
}
func (d *chartDemo) reset() { d.pause(); d.tick = 0; d.rate.Set(1); d.points.Set(nil); d.latest.Set(0) }
func (d *chartDemo) preview() yui.Component {
	d.spinner = yui.NewRegion(yui.Indicator(32, d.latest, d.running))
	return yui.Column().Padding(22).Gap(12).Children(heading("Charts and progress"),
		yui.Row().Gap(8).Children(action("Start", d.start), action("Pause", func() { d.pause(); d.studio.note("charts.feed", "pause", "") }),
			action("Reset", d.reset), yui.DropdownWith("", "Sampling rate", []string{"Slow", "Normal", "Fast"}, d.rate, func(_ int, name string) { d.studio.note("charts.rate", "change", name) })),
		card(yui.LineChart("Synthetic signal", d.points, 60),
			yui.TextFunc(func() string { return fmt.Sprintf("%s · %d of 60 samples", d.status.Get(), len(d.points.Get())) }, yui.Observe(d.status), yui.Observe(d.points))),
		card(label("Progress"), yui.Row().Gap(10).Children(d.spinner, yui.Indicator(32, d.latest, false)), yui.ProgressBar(d.latest)))
}
