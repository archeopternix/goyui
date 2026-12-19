## Media

Package `github.com/archeopternix/goyui/media`. Registered with `media.Register(registry)`. Go has no class inheritance, so each entry states what the widget is built on. Media widgets compose GoYUI controls. Image and audio work runs on workers with explicit resource limits.

### Image viewer

Description: Displays a raster image fitted to the available space, with zoom and pan. Zoom goes from 1 (fit) to 8, and pan goes from -1 to 1 on each axis. When zoomed in, dragging pans the image. Sliders and a "Fit image" button control the view. Built from a raster view and slider controls. Load untrusted files with `DecodeImage`.

Public API:
- `ImageViewer(source yui.ReadonlyValue[image.Image], label string, view yui.Value[ImageView], onChange func(ImageView)) yui.Component` Creates the viewer.
- `ImageView` (struct) `Zoom, PanX, PanY float32` The magnification and pan. Zoom 1 fits the image and zero pan centers it.
- `DecodeImage(ctx context.Context, r io.Reader, maxBytes, maxPixels int64) (image.Image, error)` Decodes a JPEG, PNG, or the first frame of a GIF. The compressed size and decoded pixel count are limited. The caller owns the reader.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(ImageView)`

Example: [examples/media/image-viewer/main.go](../examples/media/image-viewer/main.go)

### Thumbnail

Description: A bounded, scaled preview of an image with optional keyboard activation. The size is clamped to 1 to 512 px. When `activate` is set, a text button with the alt text opens the image. Built on `yui.Image`.

Public API:
- `Thumbnail(src image.Image, alt string, size int, activate func()) yui.Component` Creates the thumbnail.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `activate func()`

Example: [examples/media/thumbnail/main.go](../examples/media/thumbnail/main.go)

### Image gallery

Description: A virtualized grid of thumbnails selected by stable ID. Supply small thumbnails in the items and load the full-size original only when the user activates an item. Built on `yui.GridCells` with a box and an "Open selected image" button.

Public API:
- `ImageGallery(label string, items []GalleryImage, selected yui.Value[string], onSelect, onActivate func(string)) yui.Component` Creates the gallery. `onActivate` is called from the open button. A nil `onActivate` disables it.
- `GalleryImage` (struct) `ID, Label string`, `Image image.Image` A thumbnail and its alternative text.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSelect func(string)`
- `onActivate func(string)`

Example: [examples/media/image-gallery/main.go](../examples/media/image-gallery/main.go)

### Image comparison

Description: Shows two images aligned at a movable vertical split. The left part shows the first image and the right part shows the second. Both are scaled to the first image's viewport. The split is between 0 and 1. Built on a raster view and a slider.

Public API:
- `ImageComparison(first, second image.Image, description string, split yui.Value[float32], onChange func(float32)) yui.Component` Creates the comparison view.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(float32)`

Example: [examples/media/image-comparison/main.go](../examples/media/image-comparison/main.go)

### Histogram

Description: A bar chart of luminance distribution, with 256 bins from dark to light. It is built on a raster plot that uses the theme's surface and accent colors. Compute the bins with `ImageHistogram`, which samples the image within a limit so large images stay fast.

Public API:
- `Histogram(label string, bins yui.Value[[256]uint64]) yui.Component` Creates the chart.
- `ImageHistogram(ctx context.Context, src image.Image, maxSamples int) ([256]uint64, error)` Samples the image's luminance into 256 bins. Transparent pixels are ignored.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/media/histogram/main.go](../examples/media/histogram/main.go)

### Timeline

Description: A scrubber for media position, with a slider, a duration text field, and optional range selection. Positions and selections are `time.Duration` offsets from the start of the media. Use the slider for approximate scrubbing and the text field for exact times such as `1m3s`. Built on sliders, text fields, and a range editor.

Public API:
- `Timeline(duration yui.ReadonlyValue[time.Duration], position yui.Value[time.Duration], selection yui.Value[TimeRange], onSeek func(time.Duration), onSelect func(TimeRange)) yui.Component` Creates the timeline. `selection` may be nil to disable range selection.
- `TimeRange` (struct) `Start, End time.Duration` An inclusive range of offsets.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSeek func(time.Duration)`
- `onSelect func(TimeRange)`

Example: [examples/media/timeline/main.go](../examples/media/timeline/main.go)

### Crop editor

Description: Previews and applies a crop rectangle in source pixel coordinates. Users can drag on the preview or type left, top, width, and height. The crop must stay inside the image. "Apply crop" calls `apply` with the validated rectangle, and "Cancel" restores the rectangle that was used when the editor opened.

Public API:
- `CropEditor(src image.Image, label string, selection yui.Value[image.Rectangle], onChange func(image.Rectangle), apply func(image.Rectangle) error, cancel func()) yui.Component` Creates the editor. A nil or empty image shows "No image to crop".
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(image.Rectangle)`
- `apply func(image.Rectangle) error`
- `cancel func()`

Example: [examples/media/crop-editor/main.go](../examples/media/crop-editor/main.go)

### Color adjustment

Description: Previews brightness, contrast, and saturation changes on a downscaled copy of the image. Each control goes from -1 to 1, and zero preserves the source. "Apply adjustments" calls `apply` with the settings, and "Reset adjustments" restores neutral values. The source image is never modified. Use `AdjustImage` to render the full-size result.

Public API:
- `ColorAdjustment(src image.Image, label string, settings yui.Value[ColorSettings], onChange func(ColorSettings), apply func(ColorSettings) error) yui.Component` Creates the editor.
- `ColorSettings` (struct) `Brightness, Contrast, Saturation float32` Each value ranges from -1 to 1.
- `AdjustImage(ctx context.Context, src image.Image, settings ColorSettings, maxPixels int64) (*image.NRGBA, error)` Applies the settings and returns a new image. Images larger than `maxPixels` are rejected.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onChange func(ColorSettings)`
- `apply func(ColorSettings) error`

Example: [examples/media/color-adjustment/main.go](../examples/media/color-adjustment/main.go)

### Audio waveform

Description: Displays downsampled waveform peaks with a timeline for seeking and range selection. The plot uses the theme's surface and accent colors. Peaks come from `ReadWaveform`, which reads signed 16-bit little-endian mono PCM and keeps only peak bins in memory.

Public API:
- `AudioWaveform(label string, peaks yui.ReadonlyValue[[]WaveformPeak], duration yui.ReadonlyValue[time.Duration], position yui.Value[time.Duration], selection yui.Value[TimeRange], onSeek func(time.Duration), onSelect func(TimeRange)) yui.Component` Creates the waveform with a timeline underneath.
- `WaveformPeak` (struct) `Min, Max float32` Normalized minimum and maximum amplitude for one time bin.
- `ReadWaveform(ctx context.Context, r io.Reader, samples int64, bins int) ([]WaveformPeak, error)` Reads `samples` frames and reduces them to between 1 and 4096 bins.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks:
- `onSeek func(time.Duration)`
- `onSelect func(TimeRange)`

Example: [examples/media/audio-waveform/main.go](../examples/media/audio-waveform/main.go)

### Audio player

Description: Transport controls for audio playback: Play, Pause, a seek field, and a progress bar with status text. Decoding and output are handled by a host-supplied `MediaTransport`. Transport commands run on workers and are cancelled when the widget unmounts. Built on a column, a progress bar, and buttons.

Public API:
- `AudioPlayer(a *yui.App, ctx context.Context, label string, transport MediaTransport) yui.Component` Creates the player. A nil transport shows "Playback transport unavailable".
- `MediaTransport` (interface) `State() yui.ReadonlyValue[MediaState]`, `Play(context.Context) error`, `Pause(context.Context) error`, `Seek(context.Context, time.Duration) error` The host's playback engine. The host owns cleanup and end-of-stream detection.
- `MediaState` (struct) `Position, Duration time.Duration`, `Playing, Ended bool`, `Frame image.Image`, `Err error` The current playback state. `Frame` is used by video only.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/media/audio-player/main.go](../examples/media/audio-player/main.go)

### Video player

Description: Transport controls for video plus a frame display. It uses the same controls as Audio player, plus a 340 px raster view that shows `MediaState.Frame` each time a new frame is published. Decoding and frame delivery are handled by the host's `MediaTransport`. Publish immutable frames on the UI thread.

Public API:
- `VideoPlayer(a *yui.App, ctx context.Context, label string, transport MediaTransport) yui.Component` Creates the player with the frame display. The `MediaTransport` and `MediaState` types are the same as for Audio player.
- `Build() (yui.Node, error)` Builds the widget node for the layout tree.

Callbacks: None.

Example: [examples/media/video-player/main.go](../examples/media/video-player/main.go)
