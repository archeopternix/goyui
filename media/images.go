package media

import (
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"

	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"slices"

	"github.com/gogpu/ui/geometry"
	"golang.org/x/image/draw"
)

// DecodeImage decodes a JPEG, PNG or GIF with limits on compressed bytes and
// decoded pixels. The caller owns the reader and its I/O cancellation.
func DecodeImage(ctx context.Context, r io.Reader, maxBytes, maxPixels int64) (image.Image, error) {
	if maxBytes <= 0 || maxBytes == math.MaxInt64 || maxPixels <= 0 {
		return nil, errors.New("invalid image limits")
	}
	encoded, err := io.ReadAll(io.LimitReader(mediaReader{ctx, r}, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	if int64(len(encoded)) > maxBytes {
		return nil, errors.New("image exceeds compressed size limit")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("read image dimensions: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width) > maxPixels/int64(config.Height) {
		return nil, errors.New("image exceeds pixel limit")
	}
	source, _, err := image.Decode(mediaReader{ctx, bytes.NewReader(encoded)})
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return source, nil
}

type mediaReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r mediaReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

// ImageView controls magnification and pan. Zoom 1 fits the image. Pan values
// range from -1 to 1, with zero centering the image.
type ImageView struct{ Zoom, PanX, PanY float32 }

// ImageViewer displays a fitted image with zoom and pan controls. Use
// DecodeImage to load untrusted input with explicit resource limits.
func ImageViewer(source yui.ReadonlyValue[image.Image], label string, view yui.Value[ImageView], onChange func(ImageView)) yui.Component {
	zoom, x, y := yui.NewValue(float32(1)), yui.NewValue(float32(0)), yui.NewValue(float32(0))
	change := func() {
		next := ImageView{zoom.Get(), x.Get(), y.Get()}
		view.Set(next)
		if onChange != nil {
			onChange(next)
		}
	}
	content := yui.Column().Gap(8).Children(yui.Text(label).Bold(), mediaRasterDrag(label, 380,
		[]rasterBinding{watchRaster(source), watchRaster(view)}, func(w, h int) *image.RGBA {
			src := source.Get()
			if src == nil || src.Bounds().Empty() {
				return nil
			}
			r := src.Bounds()
			v := view.Get()
			z := cleanFloat(v.Zoom, 1, 8)
			if z > 1 {
				width, height := max(1, int(float32(r.Dx())/z)), max(1, int(float32(r.Dy())/z))
				left := r.Min.X + int(float32(r.Dx()-width)*(cleanFloat(v.PanX, -1, 1)+1)/2)
				top := r.Min.Y + int(float32(r.Dy()-height)*(cleanFloat(v.PanY, -1, 1)+1)/2)
				r = image.Rect(left, top, left+width, top+height)
			}
			return fitRaster(src, r, w, h)
		}, func(viewport geometry.Rect, start, end geometry.Point) {
			v := view.Get()
			if viewport.IsEmpty() || v.Zoom <= 1 {
				return
			}
			delta := end.Sub(start)
			x.Set(cleanFloat(v.PanX-2*delta.X/viewport.Width(), -1, 1))
			y.Set(cleanFloat(v.PanY-2*delta.Y/viewport.Height(), -1, 1))
			change()
		}), yui.Text("Zoom"), yui.Slider("Zoom", 1, 8, .05, zoom, func(float32) { change() }),
		yui.Text("Horizontal pan"), yui.Slider("Horizontal pan", -1, 1, .05, x, func(float32) { change() }),
		yui.Text("Vertical pan"), yui.Slider("Vertical pan", -1, 1, .05, y, func(float32) { change() }),
		yui.Button("Fit image").Secondary().Small().OnClick(func() { zoom.Set(1); x.Set(0); y.Set(0); change() }))
	return widgetutil.Watch(content, view, func(v ImageView) {
		zoom.Set(cleanFloat(v.Zoom, 1, 8))
		x.Set(cleanFloat(v.PanX, -1, 1))
		y.Set(cleanFloat(v.PanY, -1, 1))
	})
}

func cleanFloat(n, low, high float32) float32 {
	if math.IsNaN(float64(n)) {
		return min(high, max(low, 0))
	}
	return min(high, max(low, n))
}

func fitRaster(src image.Image, source image.Rectangle, w, h int) *image.RGBA {
	if w < 1 || h < 1 || source.Empty() {
		return nil
	}
	out := image.NewRGBA(image.Rectangle{Max: fittedSize(source, image.Pt(w, h))})
	draw.ApproxBiLinear.Scale(out, out.Bounds(), src, source, draw.Src, nil)
	return out
}

func fittedSize(bounds image.Rectangle, available image.Point) image.Point {
	scale := min(float64(available.X)/float64(bounds.Dx()), float64(available.Y)/float64(bounds.Dy()))
	return image.Pt(max(1, int(float64(bounds.Dx())*scale)), max(1, int(float64(bounds.Dy())*scale)))
}

// Thumbnail displays a bounded, scaled preview and offers keyboard activation.
func Thumbnail(src image.Image, alt string, size int, activate func()) yui.Component {
	size = min(512, max(1, size))
	preview := yui.Image(src, alt, size, size, 4)
	if activate == nil {
		return preview
	}
	return yui.Column().Gap(4).Children(preview, yui.Button(alt).TextOnly().Small().OnClick(activate))
}

// GalleryImage identifies a thumbnail and supplies its alternative text.
type GalleryImage struct {
	ID, Label string
	Image     image.Image
}

// ImageGallery displays a virtualized thumbnail grid selected by stable ID.
// Pass thumbnails as images and load full-resolution originals on activation.
func ImageGallery(label string, items []GalleryImage, selected yui.Value[string], onSelect, onActivate func(string)) yui.Component {
	items = slices.Clone(items)
	index := yui.NewValue(-1)
	grid := yui.GridCells(label, len(items), 154, 123, index, func(i int) yui.Component {
		item := items[i]
		return yui.Column().Gap(4).Children(yui.Image(item.Image, item.Label, 145, 92, 4), yui.Text(item.Label).Size(12))
	}, func(i int) {
		if i < 0 || i >= len(items) {
			return
		}
		selected.Set(items[i].ID)
		if onSelect != nil {
			onSelect(items[i].ID)
		}
	})
	return yui.Column().Gap(6).Children(yui.Box(yui.BoxStyle{Height: 275, Align: yui.Stretch},
		widgetutil.Watch(grid, selected, func(id string) {
			index.Set(slices.IndexFunc(items, func(item GalleryImage) bool { return item.ID == id }))
		})),
		yui.Button("Open selected image").Secondary().Small().Disabled(onActivate == nil).OnClick(func() {
			i := index.Get()
			if i >= 0 && i < len(items) {
				onActivate(items[i].ID)
			}
		}))
}

// ImageComparison displays two aligned images separated by a split from 0 to 1.
// Inputs with different dimensions are scaled to the first image's viewport.
func ImageComparison(first, second image.Image, description string, split yui.Value[float32], onChange func(float32)) yui.Component {
	return yui.Column().Gap(7).Children(mediaRaster(description, 350, []rasterBinding{watchRaster(split)}, func(w, h int) *image.RGBA {
		if first == nil || second == nil || first.Bounds().Empty() || second.Bounds().Empty() {
			return nil
		}
		base := fitRaster(first, first.Bounds(), w, h)
		if base == nil {
			return nil
		}
		out := image.NewRGBA(base.Bounds())
		draw.ApproxBiLinear.Scale(out, out.Bounds(), second, second.Bounds(), draw.Src, nil)
		left := out.Bounds()
		left.Max.X = int(float32(left.Dx()) * cleanFloat(split.Get(), 0, 1))
		draw.Draw(out, left, base, image.Point{}, draw.Src)
		return out
	}), yui.Slider("Comparison split", 0, 1, .01, split, onChange))
}
