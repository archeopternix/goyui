// Package media provides image editing and media presentation widgets for GoYUI.
//
// [DecodeImage] reads JPEG, PNG, or the first frame of a GIF within explicit
// byte and pixel limits. Use [ImageHistogram] for bounded luminance sampling.
// Gallery cells are virtualized and accept host-supplied thumbnails. Crop
// rectangles use source pixel coordinates. [AdjustImage] can apply color
// changes to a separate image within a host-provided pixel limit.
//
// Timelines and waveform selections use time.Duration offsets from the
// beginning of the media. [ReadWaveform] reads signed 16-bit little-endian mono
// PCM into bounded peak bins without retaining the full recording.
//
// [AudioPlayer] and [VideoPlayer] accept a host-owned [MediaTransport] for
// decoding and output. Transport commands run on workers with cancellation.
// Publish immutable state and frames on the UI thread and close the transport
// through the application lifecycle.
//
// GoYUI's default catalog includes media descriptors. Call [Register]
// to add the group separately.
package media
