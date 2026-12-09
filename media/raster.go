package media

import (
	"image"
	"image/color"
	"sync/atomic"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

type rasterBinding func(func()) state.Unsubscribe

func watchRaster[T any](value yui.ReadonlyValue[T]) rasterBinding {
	return func(update func()) state.Unsubscribe { return value.SubscribeForever(func(T) { update() }) }
}

func mediaRaster(alt string, height int, bindings []rasterBinding, render func(int, int) *image.RGBA) yui.Component {
	return mediaRasterDrag(alt, height, bindings, render, nil)
}

type plotColors struct{ surface, accent color.NRGBA }

func mediaPlot(alt string, height int, bindings []rasterBinding, render func(int, int, plotColors) *image.RGBA) yui.Component {
	return yui.NativeWithAppearance(func(appearance yui.AppearanceContext) widget.Widget {
		view := &mediaRasterWidget{ImageWidget: primitives.Image(nil).Alt(alt), height: height, bindings: bindings}
		view.colors = func() plotColors {
			style := appearance.Snapshot()
			return plotColors{rasterColor(style.Surface), rasterColor(style.Accent)}
		}
		view.render = func(w, h int) *image.RGBA { return render(w, h, view.drawnColors) }
		return view
	})
}

func rasterColor(c widget.Color) color.NRGBA {
	return color.NRGBA{R: uint8(c.R*255 + .5), G: uint8(c.G*255 + .5), B: uint8(c.B*255 + .5), A: uint8(c.A*255 + .5)}
}

func mediaRasterDrag(alt string, height int, bindings []rasterBinding, render func(int, int) *image.RGBA,
	drag func(viewport geometry.Rect, start, end geometry.Point)) yui.Component {
	return yui.Native(func() widget.Widget {
		view := &mediaRasterWidget{ImageWidget: primitives.Image(nil).Alt(alt), height: height, bindings: bindings, render: render}
		if drag == nil {
			return view
		}
		var start, end geometry.Point
		view.drag = gesture.NewDragRecognizer(gesture.DragConfig{
			OnDragStart:  func(data gesture.DragStartDetails) { start = data.GlobalPosition; end = start },
			OnDragUpdate: func(data gesture.DragUpdateDetails) { end = data.GlobalPosition },
			OnDragEnd:    func(gesture.DragEndDetails) { drag(view.ScreenBounds(), start, end) },
		})
		return view
	})
}

type mediaRasterWidget struct {
	*primitives.ImageWidget
	height      int
	bindings    []rasterBinding
	render      func(int, int) *image.RGBA
	colors      func() plotColors
	drawnColors plotColors
	revision    atomic.Uint64
	drawn       uint64
	size        image.Point
	cache       *image.RGBA
	drag        *gesture.DragRecognizer
}

func (w *mediaRasterWidget) GestureHitTest(geometry.Point) []gesture.Recognizer {
	if w.drag == nil {
		return nil
	}
	return []gesture.Recognizer{w.drag}
}

func (w *mediaRasterWidget) Unmount() {
	if w.drag != nil {
		w.drag.Dispose()
	}
}

func (w *mediaRasterWidget) Mount(ctx widget.Context) {
	for _, subscribe := range w.bindings {
		stop := subscribe(func() { w.revision.Add(1); w.SetNeedsRedraw(true); ctx.Invalidate() })
		w.AddBinding(widgetutil.Unbind(stop))
	}
}

func (w *mediaRasterWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := float32(640)
	if c.HasBoundedWidth() {
		width = c.MaxWidth
	}
	size := c.Constrain(geometry.Sz(width, float32(w.height)))
	w.SetBounds(geometry.FromPointSize(w.Bounds().Min, size))
	return size
}

func (w *mediaRasterWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	bounds := w.Bounds()
	if bounds.IsEmpty() {
		return
	}
	size := rasterSize(bounds)
	revision := w.revision.Load()
	var colors plotColors
	if w.colors != nil {
		colors = w.colors()
	}
	if size != w.size || revision != w.drawn || colors != w.drawnColors {
		w.drawnColors = colors
		w.cache = w.render(size.X, size.Y)
		w.size, w.drawn = size, revision
	}
	if w.cache == nil {
		return
	}
	p := bounds.Center().Sub(geometry.Pt(float32(w.cache.Bounds().Dx())/2, float32(w.cache.Bounds().Dy())/2))
	canvas.PushClip(bounds)
	canvas.DrawImage(w.cache, p)
	canvas.PopClip()
}

func rasterSize(bounds geometry.Rect) image.Point {
	return image.Pt(min(1920, int(bounds.Width())), min(1080, int(bounds.Height())))
}
