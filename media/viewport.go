package media

import (
	"image"
	"math"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
	"golang.org/x/image/draw"
)

// ViewportState gives logical pixels per source pixel (zero fits, one is
// actual size). Pan is an offset from the centered image in logical pixels.
type ViewportState struct {
	Zoom float64
	Pan  image.Point
}

// ViewportOptions configures a single or split image. The comparison image
// is registered to the primary image's extent, even for different proxy sizes.
type ViewportOptions struct {
	Label              string
	Height             int
	View               yui.Value[ViewportState]
	Compare            yui.ReadonlyValue[image.Image]
	Split              yui.Value[float32]
	MinSplit, MaxSplit float32
	OnPick             func(image.Point)
	OnHover            func(image.Point)
	// Overlay draws above both layers. The rectangles are the full primary
	// extent and visible viewport in canvas coordinates.
	Overlay func(widget.Canvas, image.Rectangle, image.Rectangle)
}

// ImageViewport displays observable immutable images. Publish new buffers
// on the UI thread. The two layers are sampled only on source or view changes.
func ImageViewport(source yui.ReadonlyValue[image.Image], options ViewportOptions) yui.Component {
	return yui.Native(func() widget.Widget {
		o := options
		if o.View == nil {
			o.View = yui.NewValue(ViewportState{})
		}
		if o.Split == nil {
			o.Split = yui.NewValue(float32(.5))
		}
		if !(o.MinSplit >= 0 && o.MaxSplit <= 1 && o.MinSplit < o.MaxSplit) {
			o.MinSplit, o.MaxSplit = 0, 1
		}
		return &viewport{ImageWidget: primitives.Image(nil).Alt(o.Label), o: o, first: viewLayer{source: source}, second: viewLayer{source: o.Compare}}
	})
}

type viewLayer struct {
	source      yui.ReadonlyValue[image.Image]
	frame, clip image.Rectangle
	pixels      *image.RGBA
}

func (l *viewLayer) sample(frame, clip image.Rectangle) *image.RGBA {
	if l.source == nil {
		return nil
	}
	if l.pixels != nil && l.frame == frame && l.clip == clip {
		return l.pixels
	}
	src := l.source.Get()
	if src == nil || src.Bounds().Empty() || clip.Empty() {
		return nil
	}
	l.frame, l.clip = frame, clip
	l.pixels = image.NewRGBA(image.Rectangle{Max: clip.Size()})
	// Scale directly into the visible area, never allocate a zoom-sized image.
	draw.ApproxBiLinear.Scale(l.pixels, frame.Sub(clip.Min), src, src.Bounds(), draw.Src, nil)
	return l.pixels
}

type viewport struct {
	*primitives.ImageWidget
	o                        ViewportOptions
	first, second            viewLayer
	dragging, divider, moved bool
	start, pan               image.Point
}

func (v *viewport) Mount(ctx widget.Context) {
	invalidate := func() { v.SetNeedsRedraw(true); ctx.Invalidate() }
	for _, layer := range []*viewLayer{&v.first, &v.second} {
		if layer.source != nil {
			v.AddBinding(widgetutil.Unbind(layer.source.SubscribeForever(func(image.Image) { layer.pixels = nil; invalidate() })))
		}
	}
	v.AddBinding(widgetutil.Unbind(watchRaster(v.o.View)(invalidate)))
	v.AddBinding(widgetutil.Unbind(watchRaster(v.o.Split)(invalidate)))
}
func (v *viewport) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	w, h := float32(640), float32(v.o.Height)
	if c.HasBoundedWidth() {
		w = c.MaxWidth
	}
	if h <= 0 {
		h = 400
		if c.HasBoundedHeight() {
			h = c.MaxHeight
		}
	}
	size := c.Constrain(geometry.Sz(w, h))
	v.SetBounds(geometry.FromPointSize(v.Bounds().Min, size))
	return size
}
func point(p geometry.Point) image.Point {
	return image.Pt(int(math.Floor(float64(p.X))), int(math.Floor(float64(p.Y))))
}
func rect(r image.Rectangle) geometry.Rect {
	return geometry.NewRect(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()))
}
func frameFor(src, box image.Rectangle, s ViewportState) image.Rectangle {
	if src.Empty() || box.Empty() {
		return image.Rectangle{}
	}
	size := fittedSize(src, box.Size())
	if s.Zoom > 0 {
		z := min(64, s.Zoom)
		size = image.Pt(max(1, int(math.Round(float64(src.Dx())*z))), max(1, int(math.Round(float64(src.Dy())*z))))
	}
	p := box.Min.Add(box.Size().Sub(size).Div(2)).Add(s.Pan)
	return image.Rectangle{Min: p, Max: p.Add(size)}
}
func sourcePoint(p image.Point, frame, src image.Rectangle) image.Point {
	d := p.Sub(frame.Min)
	return src.Min.Add(image.Pt(d.X*src.Dx()/frame.Dx(), d.Y*src.Dy()/frame.Dy()))
}
func (v *viewport) frames() (image.Rectangle, image.Rectangle, image.Rectangle) {
	b := v.Bounds()
	box := image.Rect(0, 0, int(b.Width()), int(b.Height()))
	if v.first.source == nil || v.first.source.Get() == nil {
		return box, image.Rectangle{}, image.Rectangle{}
	}
	src := v.first.source.Get().Bounds()
	return box, frameFor(src, box, v.o.View.Get()), src
}
func (v *viewport) split(w int) int {
	return int(float32(w) * cleanFloat(v.o.Split.Get(), v.o.MinSplit, v.o.MaxSplit))
}
func (v *viewport) comparing() bool {
	return v.second.source != nil && v.second.source.Get() != nil && !v.second.source.Get().Bounds().Empty()
}
func (v *viewport) Draw(_ widget.Context, c widget.Canvas) {
	box, frame, _ := v.frames()
	clip := box.Intersect(frame)
	if clip.Empty() {
		return
	}
	offset := point(v.Bounds().Min)
	pos := clip.Min.Add(offset)
	at := geometry.Pt(float32(pos.X), float32(pos.Y))
	c.PushClip(v.Bounds())
	defer c.PopClip()
	paint := func(layer *viewLayer, region image.Rectangle) {
		if region.Empty() {
			return
		}
		if pixels := layer.sample(frame, clip); pixels != nil {
			c.PushClip(rect(region.Add(offset)))
			c.DrawImage(pixels, at)
			c.PopClip()
		}
	}
	if v.comparing() {
		x := v.split(box.Dx())
		paint(&v.first, image.Rect(0, 0, x, box.Dy()))
		paint(&v.second, image.Rect(x, 0, box.Dx(), box.Dy()))
		c.DrawRect(geometry.NewRect(float32(x+offset.X), float32(offset.Y), 1, float32(box.Dy())), widget.ColorWhite)
		c.DrawCircle(geometry.Pt(float32(x+offset.X), float32(offset.Y+box.Dy()/2)), 5, widget.ColorWhite)
	} else {
		paint(&v.first, box)
	}
	if v.o.Overlay != nil {
		v.o.Overlay(c, frame.Add(offset), box.Add(offset))
	}
}

func (v *viewport) Event(ctx widget.Context, e event.Event) bool {
	box, frame, src := v.frames()
	if m, ok := e.(*event.MouseEvent); ok && m.IsRelease() && m.IsLeftButton() && v.dragging {
		v.dragging = false
		if pc, ok := ctx.(widget.PointerCapturer); ok {
			pc.ReleasePointer(v)
		}
		p := point(m.GlobalPosition.Sub(v.ScreenBounds().Min))
		if !v.moved && !v.divider && p.In(frame) && p.In(box) && v.o.OnPick != nil {
			v.o.OnPick(sourcePoint(p, frame, src))
		}
		return true
	}
	if frame.Empty() {
		return false
	}
	s := v.o.View.Get()
	switch m := e.(type) {
	case *event.WheelEvent:
		p := point(m.Position.Sub(v.Bounds().Min))
		if !p.In(box) || m.Delta.Y == 0 {
			return false
		}
		factor := 1.2
		if m.Delta.Y > 0 {
			factor = 1 / factor
		}
		s.Zoom = max(1/float64(max(src.Dx(), src.Dy())), min(64, float64(frame.Dx())/float64(src.Dx())*factor))
		next := frameFor(src, box, s)
		d := p.Sub(frame.Min)
		s.Pan = s.Pan.Add(p.Sub(next.Min)).Sub(image.Pt(d.X*next.Dx()/frame.Dx(), d.Y*next.Dy()/frame.Dy()))
		v.o.View.Set(s)
		return true
	case *event.MouseEvent:
		p := point(m.GlobalPosition.Sub(v.ScreenBounds().Min))
		if !v.dragging {
			p = point(m.Position.Sub(v.Bounds().Min))
		}
		near := v.comparing() && math.Abs(float64(p.X-v.split(box.Dx()))) <= 12
		switch {
		case m.IsDoubleClick() && near:
			v.o.Split.Set(cleanFloat(.5, v.o.MinSplit, v.o.MaxSplit))
			return true
		case m.IsPress() && m.IsLeftButton() && p.In(box):
			v.start, v.pan, v.dragging, v.divider, v.moved = p, s.Pan, true, near, false
			if pc, ok := ctx.(widget.PointerCapturer); ok {
				pc.CapturePointer(v)
			}
			return true
		case m.IsMove() && v.dragging:
			v.moved = v.moved || p != v.start
			if v.divider {
				v.o.Split.Set(cleanFloat(float32(p.X)/float32(box.Dx()), v.o.MinSplit, v.o.MaxSplit))
			} else {
				s.Pan = v.pan.Add(p.Sub(v.start))
				v.o.View.Set(s)
			}
			return true
		case m.IsMove() && p.In(frame) && v.o.OnHover != nil:
			v.o.OnHover(sourcePoint(p, frame, src))
		}
	}
	return false
}
