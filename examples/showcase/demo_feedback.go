package main

import (
	"fmt"
	"time"

	yui "github.com/archeopternix/goyui"
)

type feedbackDemo struct {
	studio              *studio
	message             yui.Value[string]
	count               yui.Value[int]
	selected            yui.Value[bool]
	notification, toast *yui.Region
	timer               *time.Timer
	generation          uint64
	toasts              []string
	nextToast           int
}

func newFeedbackDemo(s *studio) *feedbackDemo {
	return &feedbackDemo{studio: s, message: yui.NewValue(""), count: yui.NewValue(0), selected: yui.NewValue(false)}
}
func (d *feedbackDemo) record(action, text string) {
	d.message.Set(text)
	d.studio.note("feedback", action, text)
}
func (d *feedbackDemo) showToast() {
	if len(d.toasts) == 3 {
		d.record("queue", "Toast queue is full.")
		return
	}
	d.nextToast++
	d.toasts = append(d.toasts, fmt.Sprintf("Preferences saved (%d)", d.nextToast))
	if len(d.toasts) == 1 {
		d.presentToast()
	}
}
func (d *feedbackDemo) presentToast() {
	d.generation++
	current := d.generation
	if d.timer != nil {
		d.timer.Stop()
	}
	if len(d.toasts) == 0 {
		d.studio.replace(d.toast, nil)
		return
	}
	d.studio.replace(d.toast, yui.Toast(d.toasts[0], func() { d.dismissToast("dismiss") }))
	d.timer = time.AfterFunc(2500*time.Millisecond, func() {
		_ = d.studio.app.Post(d.studio.ctx, func() {
			if current == d.generation && d.studio.page.Get() == feedbackID {
				d.dismissToast("timeout")
			}
		})
	})
}
func (d *feedbackDemo) dismissToast(reason string) {
	if len(d.toasts) == 0 {
		return
	}
	d.record(reason, d.toasts[0])
	d.toasts = d.toasts[1:]
	d.presentToast()
}
func (d *feedbackDemo) clearToast() {
	d.toasts = nil
	d.presentToast()
}
func (d *feedbackDemo) reset() {
	d.clearToast()
	d.nextToast = 0
	d.message.Set("")
	d.count.Set(0)
	d.selected.Set(false)
	d.studio.replace(d.notification, nil)
}
func (d *feedbackDemo) preview() yui.Component {
	s := d.studio
	d.notification, d.toast = yui.NewRegion(nil), yui.NewRegion(nil)
	d.presentToast()
	notify := func(severity string, level yui.NotificationSeverity) {
		d.studio.replace(d.notification, yui.NotificationWithSeverity(level, severity+" notification", "Acknowledge this sample notification.",
			func() { d.record("action", severity+" acknowledged"); s.replace(d.notification, nil) },
			func() { d.record("dismiss", severity+" dismissed"); s.replace(d.notification, nil) }))
		d.record("show", severity)
	}
	step := yui.NewValue(1)
	progress := yui.NewValue(.5)
	advance := func() { step.Set((step.Get() + 1) % 3); progress.Set(float64(step.Get()) / 2) }
	buttonStyle := yui.ButtonStyle{Height: 48, IconSize: 22, Gap: 10, FullColor: true}
	dismissal := yui.DialogOptions{KeepOpenOnBackdrop: true}
	return yui.Column().Padding(22).Gap(12).Children(heading("Dialogs and feedback"),
		card(label("Dialogs"), yui.Row().Gap(8).Children(
			action("Alert", func() {
				s.app.AlertWithOptions("Sample alert", "This is an informational message.", dismissal)
				d.record("alert", "Alert opened")
			}),
			action("Confirm", func() {
				s.app.ShowError("Confirm", s.app.ConfirmWithOptions("Apply sample changes?", "The demo records your choice.", dismissal, func(yes bool) {
					if yes {
						d.record("confirm", "Confirmed")
					} else {
						d.record("cancel", "Cancelled")
					}
				}))
			}),
			action("Custom dialog", func() {
				s.app.ShowError("Open dialog", s.app.ShowDialogWithOptions("Custom dialog", card(yui.Text("GoYUI components inside a dialog.")), dismissal, nil,
					yui.DialogAction{Label: "Close", Default: true, Action: func() { d.record("close", "Custom dialog closed") }}))
			})),
			yui.Popover("Show popover", card(yui.Text("Anchored to this button.")),
				func() { d.record("open", "Popover opened") }, func() { d.record("dismiss", "Popover dismissed") })),
		card(label("Review workflow"), yui.Stepper([]string{"Select", "Review", "Finish"}, step),
			yui.Box(yui.BoxStyle{Dashed: true, Surface: yui.AccentTint, PaddingX: 12, PaddingY: 10, Radius: 10, Gap: 6, Align: yui.Stretch},
				yui.Text("Documents / Shared library / Drafts / Research / Background material / Annual report / Field observations.pdf").MiddleEllipsis().OnActivate(advance),
				yui.TextField("Reference").Bind(yui.NewValue("")).TrailingHint("(optional)").Style(yui.FieldStyle{Height: 40, Radius: 8, LabelSize: 14, BoldLabel: true})),
			yui.Row().Gap(8).Children(yui.StatusChip("Ready", yui.StatusSuccess, nil), yui.StatusChip("Missing", yui.StatusError, nil), yui.StatusChip("Review", yui.StatusWarning, advance)),
			yui.ProgressBarWithLabel(progress, false),
			yui.Row().Gap(10).Children(yui.Button("Previous").Style(buttonStyle).Icon(s.artwork).Secondary().Disabled(true),
				yui.Button("Review").Style(buttonStyle).Icon(s.artwork).Secondary().OnClick(advance),
				yui.Button("Next").Primary().Icon(s.artwork).Style(yui.ButtonStyle{Above: true, Height: 72, IconSize: 28, LabelSize: 15, Bold: true, BaselineInset: 16, FullColor: true}).OnClick(advance)),
			yui.Box(yui.BoxStyle{Height: 112, Align: yui.Stretch}, yui.VirtualRows("Records", 500, 32, func(i int) yui.Component {
				status := "Ready"
				tone := yui.StatusSuccess
				if i%4 == 0 {
					status = "Unchecked"
					tone = yui.StatusNeutral
				}
				return yui.Row().Children(yui.Expanded(yui.Text(fmt.Sprintf("Record %d", i+1))), yui.StatusChip(status, tone, nil))
			}))),
		card(label("Badges and chips"), yui.Row().Gap(8).Children(yui.Badge(d.count, true),
			action("Increment", func() { d.count.Set(d.count.Get() + 1); d.record("increment", fmt.Sprint(d.count.Get())) }),
			yui.Chip("Filter", d.selected, func(on bool) { d.record("chip", fmt.Sprint(on)) }))),
		card(label("Notifications"), yui.Row().Gap(8).Children(action("Info", func() { notify("Info", yui.NotificationInfo) }),
			action("Warning", func() { notify("Warning", yui.NotificationWarning) }), action("Error", func() { notify("Error", yui.NotificationError) }), action("Show toast", d.showToast)),
			d.notification, d.toast), yui.BoundLabel(d.message))
}
