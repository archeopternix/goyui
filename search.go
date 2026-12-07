package yui

import (
	"context"
	"time"
)

// SearchBox coalesces text edits on the UI thread and submits immediately on Enter.
func (a *App) SearchBox(ctx context.Context, label string, value Value[string], delay time.Duration, search func(string)) *TextFieldBuilder {
	var timer *time.Timer
	var generation uint64
	invalidate := func() {
		generation++
		if timer != nil {
			timer.Stop()
		}
	}
	return TextField(label).Bind(value).OnChange(func(text string) {
		invalidate()
		current := generation
		timer = time.AfterFunc(delay, func() {
			_ = a.Post(ctx, func() {
				if current == generation && value.Get() == text && search != nil {
					search(text)
				}
			})
		})
	}).OnSubmit(func(text string) {
		invalidate()
		if search != nil && ctx.Err() == nil {
			search(text)
		}
	})
}
