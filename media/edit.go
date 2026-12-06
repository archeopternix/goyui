package media

import (
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"

	"context"
	"errors"
	"image"
	"image/color"
	"math"

	"github.com/gogpu/ui/geometry"
	"golang.org/x/image/draw"
)

// ImageHistogram samples an image's luminance into 256 bins. Sampling work is
// bounded by maxSamples and transparent pixels do not contribute.
func ImageHistogram(ctx context.Context, src image.Image, maxSamples int) ([256]uint64, error) {
	var bins [256]uint64
	if src == nil || maxSamples <= 0 {
		return bins, errors.New("an image and positive sample limit are required")
	}
	bounds := src.Bounds()
	if bounds.Empty() {
		return bins, nil
	}
	width, height := bounds.Dx(), bounds.Dy()
	cols := min(width, maxSamples, max(1, int(math.Sqrt(float64(maxSamples)*float64(width)/float64(height)))))
	rows := min(height, max(1, maxSamples/cols))
	for y := 0; y < rows; y++ {
		if err := ctx.Err(); err != nil {
			return bins, err
		}
		for x := 0; x < cols; x++ {
			px := bounds.Min.X + int((float64(x)+.5)*float64(width)/float64(cols))
			py := bounds.Min.Y + int((float64(y)+.5)*float64(height)/float64(rows))
			p := color.NRGBAModel.Convert(src.At(px, py)).(color.NRGBA)
			if p.A != 0 {
				bins[(54*int(p.R)+183*int(p.G)+19*int(p.B))/256]++
			}
		}
	}
	return bins, nil
}

// Histogram draws a luminance distribution returned by ImageHistogram.
func Histogram(label string, bins yui.Value[[256]uint64]) yui.Component {
	return yui.Column().Gap(4).Children(yui.Text(label).Bold(), mediaRaster(label, 145, []rasterBinding{watchRaster(bins)}, func(w, h int) *image.RGBA {
		data := bins.Get()
		peak := uint64(1)
		for _, count := range data {
			peak = max(peak, count)
		}
		canvas := plotBackground(w, h)
		for i, count := range data {
			x0, x1 := i*w/256, (i+1)*w/256
			magnitude := int(float64(count) * float64(h) / float64(peak))
			if magnitude > 0 {
				plotBar(canvas, x0, h-magnitude, max(x0+1, x1), h)
			}
		}
		return canvas
	}), yui.Text("Dark to light").Size(12))
}

func plotBackground(width, height int) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.RGBA{R: 18, G: 29, B: 42, A: 255}), image.Point{}, draw.Src)
	return canvas
}

func plotBar(canvas *image.RGBA, x0, y0, x1, y1 int) {
	draw.Draw(canvas, image.Rect(x0, y0, x1, y1), image.NewUniform(color.RGBA{R: 102, G: 217, B: 207, A: 255}), image.Point{}, draw.Src)
}

// CropEditor previews a crop in source pixel coordinates. Apply delivers the
// validated rectangle and Cancel restores the rectangle used to open the editor.
func CropEditor(src image.Image, label string, selection yui.Value[image.Rectangle], onChange func(image.Rectangle), apply func(image.Rectangle) error, cancel func()) yui.Component {
	if src == nil || src.Bounds().Empty() {
		return yui.Text("No image to crop")
	}
	bounds := src.Bounds()
	valid := func(rect image.Rectangle) bool { return !rect.Empty() && rect.In(bounds) }
	initial := selection.Get()
	if !valid(initial) {
		initial = bounds
	}
	x, y := yui.NewValue(initial.Min.X), yui.NewValue(initial.Min.Y)
	width, height := yui.NewValue(initial.Dx()), yui.NewValue(initial.Dy())
	problem := yui.NewValue("")
	preview := yui.NewValue(initial)
	var publishing bool
	publish := func(next image.Rectangle) {
		problem.Set("")
		preview.Set(next)
		publishing = true
		selection.Set(next)
		publishing = false
		if onChange != nil {
			onChange(next)
		}
	}
	change := func() {
		origin := image.Pt(x.Get(), y.Get())
		if !origin.In(bounds) || width.Get() > bounds.Max.X-origin.X || height.Get() > bounds.Max.Y-origin.Y {
			problem.Set("Keep the crop inside the image")
			return
		}
		next := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(width.Get(), height.Get()))}
		publish(next)
	}
	field := func(label string, value yui.Value[int], min, max int) *yui.TextFieldBuilder {
		return widgetutil.IntegerField(label, value, min, max, func(int) { change() })
	}
	left := field("Left", x, bounds.Min.X, bounds.Max.X-1)
	top := field("Top", y, bounds.Min.Y, bounds.Max.Y-1)
	w := field("Width", width, 1, bounds.Dx())
	h := field("Height", height, 1, bounds.Dy())
	status := yui.NewValue("")
	reset := func() {
		x.Set(initial.Min.X)
		y.Set(initial.Min.Y)
		width.Set(initial.Dx())
		height.Set(initial.Dy())
		preview.Set(initial)
		selection.Set(initial)
		problem.Set("")
		status.Set("")
		if cancel != nil {
			cancel()
		}
	}
	content := yui.Column().Gap(8).Children(yui.Text(label).Bold(), mediaRasterDrag(label, 280, []rasterBinding{watchRaster(preview)}, func(w, h int) *image.RGBA {
		small := fitRaster(src, bounds, w, h)
		if small == nil {
			return nil
		}
		lines := preview.Get().Sub(bounds.Min)
		project := func(p image.Point) image.Point {
			return image.Pt(int(float64(p.X)*float64(small.Bounds().Dx())/float64(bounds.Dx())),
				int(float64(p.Y)*float64(small.Bounds().Dy())/float64(bounds.Dy())))
		}
		minimum, maximum := project(lines.Min), project(lines.Max)
		ink := image.NewUniform(color.White)
		for _, edge := range []image.Rectangle{
			image.Rect(minimum.X, minimum.Y, maximum.X, minimum.Y+2),
			image.Rect(minimum.X, maximum.Y-2, maximum.X, maximum.Y),
			image.Rect(minimum.X, minimum.Y, minimum.X+2, maximum.Y),
			image.Rect(maximum.X-2, minimum.Y, maximum.X, maximum.Y),
		} {
			draw.Draw(small, edge, ink, image.Point{}, draw.Src)
		}
		return small
	}, func(viewport geometry.Rect, start, end geometry.Point) {
		if viewport.IsEmpty() {
			return
		}
		size := fittedSize(bounds, rasterSize(viewport))
		origin := viewport.Center().Sub(geometry.Pt(float32(size.X)/2, float32(size.Y)/2))
		project := func(at geometry.Point) image.Point {
			x := cleanFloat((at.X-origin.X)/float32(size.X), 0, 1)
			y := cleanFloat((at.Y-origin.Y)/float32(size.Y), 0, 1)
			return bounds.Min.Add(image.Pt(int(math.Round(float64(x)*float64(bounds.Dx()))), int(math.Round(float64(y)*float64(bounds.Dy())))))
		}
		if !geometry.FromPointSize(origin, geometry.Sz(float32(size.X), float32(size.Y))).Contains(start) {
			return
		}
		a, b := project(start), project(end)
		next := image.Rect(a.X, a.Y, b.X, b.Y)
		if !next.Empty() {
			selection.Set(next)
			if onChange != nil {
				onChange(next)
			}
		}
	}), yui.Grid(2).Gap(8).Children(left, top, w, h), yui.BoundLabel(problem), yui.BoundLabel(status),
		yui.Row().Gap(8).Children(yui.Button("Apply crop").Primary().OnClick(func() {
			for _, input := range []*yui.TextFieldBuilder{left, top, w, h} {
				if err := input.ValidationError(); err != nil {
					status.Set(err.Error())
					return
				}
			}
			if problem.Get() != "" || apply == nil {
				return
			}
			status.Set("")
			if err := apply(preview.Get()); err != nil {
				status.Set(err.Error())
			}
		}), yui.Button("Cancel").Secondary().OnClick(reset)))
	return widgetutil.Watch(content, selection, func(next image.Rectangle) {
		if publishing || !valid(next) {
			return
		}
		x.Set(next.Min.X)
		y.Set(next.Min.Y)
		width.Set(next.Dx())
		height.Set(next.Dy())
		preview.Set(next)
		problem.Set("")
		status.Set("")
	})
}

// ColorSettings controls brightness, contrast and saturation. Each adjustment
// ranges from -1 to 1, with zero preserving the source.
type ColorSettings struct{ Brightness, Contrast, Saturation float32 }

// AdjustImage applies color settings without modifying the source image.
func AdjustImage(ctx context.Context, src image.Image, settings ColorSettings, maxPixels int64) (*image.NRGBA, error) {
	if src == nil || src.Bounds().Empty() {
		return nil, errors.New("no image to adjust")
	}
	b := src.Bounds()
	if maxPixels <= 0 || int64(b.Dx()) > maxPixels/int64(b.Dy()) {
		return nil, errors.New("image exceeds adjustment pixel limit")
	}
	out := image.NewNRGBA(b)
	brightness := float64(cleanFloat(settings.Brightness, -1, 1))
	contrast := 1 + float64(cleanFloat(settings.Contrast, -1, 1))
	saturation := 1 + float64(cleanFloat(settings.Saturation, -1, 1))
	adjust := func(input uint8, luminance float64) uint8 {
		channel := luminance + (float64(input)-luminance)*saturation
		return uint8(math.Round(min(255, max(0, (channel-127.5)*contrast+127.5+255*brightness))))
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := b.Min.X; x < b.Max.X; x++ {
			p := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			luma := (54*float64(p.R) + 183*float64(p.G) + 19*float64(p.B)) / 256
			out.SetNRGBA(x, y, color.NRGBA{R: adjust(p.R, luma), G: adjust(p.G, luma), B: adjust(p.B, luma), A: p.A})
		}
	}
	return out, nil
}

// ColorAdjustment shows a non-destructive preview and applies typed settings
// through the host. Reset restores neutral controls.
func ColorAdjustment(src image.Image, label string, settings yui.Value[ColorSettings], onChange func(ColorSettings), apply func(ColorSettings) error) yui.Component {
	if src == nil || src.Bounds().Empty() {
		return yui.Text("No image to adjust")
	}
	initial := settings.Get()
	brightness, contrast, saturation := yui.NewValue(initial.Brightness), yui.NewValue(initial.Contrast), yui.NewValue(initial.Saturation)
	status := yui.NewValue("")
	publish := func() {
		next := ColorSettings{brightness.Get(), contrast.Get(), saturation.Get()}
		settings.Set(next)
		if onChange != nil {
			onChange(next)
		}
	}
	control := func(label string, value yui.Value[float32]) yui.Component {
		return yui.Column().Gap(4).Children(yui.Text(label), yui.Slider(label, -1, 1, .02, value, func(float32) { publish() }))
	}
	content := yui.Column().Gap(8).Children(yui.Text(label).Bold(), mediaRaster(label, 300, []rasterBinding{watchRaster(settings)}, func(w, h int) *image.RGBA {
		small := fitRaster(src, src.Bounds(), min(640, w), min(480, h))
		if small == nil {
			return nil
		}
		adjusted, err := AdjustImage(context.Background(), small, settings.Get(), 640*480)
		if err != nil {
			return small
		}
		draw.Draw(small, small.Bounds(), adjusted, adjusted.Bounds().Min, draw.Src)
		return small
	}), control("Brightness", brightness), control("Contrast", contrast), control("Saturation", saturation),
		yui.Row().Gap(8).Children(yui.Button("Apply adjustments").Primary().Disabled(apply == nil).OnClick(func() {
			status.Set("")
			if err := apply(settings.Get()); err != nil {
				status.Set(err.Error())
			}
		}), yui.Button("Reset adjustments").Secondary().OnClick(func() {
			brightness.Set(0)
			contrast.Set(0)
			saturation.Set(0)
			publish()
			status.Set("")
		})), yui.BoundLabel(status))
	return widgetutil.Watch(content, settings, func(next ColorSettings) {
		brightness.Set(cleanFloat(next.Brightness, -1, 1))
		contrast.Set(cleanFloat(next.Contrast, -1, 1))
		saturation.Set(cleanFloat(next.Saturation, -1, 1))
	})
}
