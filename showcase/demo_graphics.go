package showcase

import (
	"fmt"
	"math"
	"time"

	yui "github.com/archeopternix/goyui"
)

type graphicsDemo struct {
	studio                  *studio
	revision                yui.Value[int]
	position                yui.Value[float64]
	status                  yui.Value[string]
	gpu                     *yui.Region
	timer                   *time.Timer
	width, tick, generation int
	running                 bool
}

func newGraphicsDemo(s *studio) *graphicsDemo {
	return &graphicsDemo{studio: s, revision: yui.NewValue(0), position: yui.NewValue(float64(0)), status: yui.NewValue(""), width: 280}
}

func (d *graphicsDemo) pause() {
	d.running = false
	d.generation++
	if d.timer != nil {
		d.timer.Stop()
	}
}

func (d *graphicsDemo) schedule() {
	current := d.generation
	d.timer = time.AfterFunc(50*time.Millisecond, func() {
		_ = d.studio.app.Post(d.studio.ctx, func() {
			if current != d.generation {
				return
			}
			d.tick++
			d.position.Set((1 - math.Cos(float64(d.tick)*.17)) / 2)
			d.schedule()
		})
	})
}

func (d *graphicsDemo) reset() {
	d.pause()
	d.tick = 0
	d.revision.Set(0)
	d.position.Set(0)
	d.status.Set("")
	d.width = 280
	d.studio.replace(d.gpu, d.view())
}

func (d *graphicsDemo) view() yui.Component {
	return frame(d.width, 152, d.studio.app.TriangleView(d.width, 152, d.position, func(err error) {
		d.pause()
		d.status.Set("GPU view unavailable. " + err.Error())
	}))
}

func (d *graphicsDemo) preview() yui.Component {
	d.gpu = yui.NewRegion(d.view())
	tile := func() yui.Component {
		version := yui.TextFunc(func() string { return fmt.Sprintf("Revision %d", d.revision.Get()) }, yui.Observe(d.revision))
		return yui.Stack(yui.End, yui.Box(yui.BoxStyle{Height: 100, Width: 240, Radius: 8, Surface: yui.AccentTint, Border: true}), card(version))
	}
	return yui.Column().Padding(22).Gap(12).Children(heading("Graphics and rendering"),
		card(yui.Grid(2).Gap(12).Children(
			yui.Column().Gap(8).Children(label("Cached subtree"), yui.RepaintBoundary(tile())),
			yui.Column().Gap(8).Children(label("Uncached subtree"), tile())),
			action("Invalidate drawing", func() {
				d.revision.Set(d.revision.Get() + 1)
				d.studio.note("graphics.cache", "invalidate", fmt.Sprint(d.revision.Get()))
			})),
		card(label("GPU triangle"), d.gpu, yui.BoundLabel(d.status), yui.Row().Gap(8).Children(
			action("Animate", func() {
				if !d.running && d.status.Get() == "" {
					d.running = true
					d.schedule()
					d.studio.note("graphics.gpu", "start", "Triangle animation")
				}
			}),
			action("Pause", func() { d.pause(); d.studio.note("graphics.gpu", "pause", "Triangle animation") }),
			action("Resize", func() {
				d.width = 640 - d.width
				d.status.Set("")
				d.studio.replace(d.gpu, d.view())
				d.studio.note("graphics.gpu", "resize", fmt.Sprint(d.width))
			}))))
}
