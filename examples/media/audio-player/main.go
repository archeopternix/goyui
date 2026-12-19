package main

import (
	"log"
	"context"
	"time"
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/media"
)

type fakeTransport struct {
	st yui.Value[media.MediaState]
}

func (t *fakeTransport) State() yui.ReadonlyValue[media.MediaState] { return t.st.AsReadonly() }
func (t *fakeTransport) Play(ctx context.Context) error { s := t.st.Get(); s.Playing = true; t.st.Set(s); return nil }
func (t *fakeTransport) Pause(ctx context.Context) error { s := t.st.Get(); s.Playing = false; t.st.Set(s); return nil }
func (t *fakeTransport) Seek(ctx context.Context, d time.Duration) error { s := t.st.Get(); s.Position = d; t.st.Set(s); return nil }
// Replace fakeTransport with a real decoder; publish state on the UI thread.

func main() {
	app := yui.NewDesktop("Audio Player", 480, 360, 320, 240)
	tr := &fakeTransport{st: yui.NewValue(media.MediaState{Duration: time.Minute})}
	if err := app.SetContent(yui.Column().Gap(10).Padding(16).Children(
		media.AudioPlayer(app, context.Background(), "Podcast", tr),
	)); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
