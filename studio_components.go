package yui

import (
	"fmt"
	"strings"

	"github.com/gogpu/ui/core/docking"
	"github.com/gogpu/ui/core/stripe"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// Stripe creates a labeled side navigation strip.
func Stripe(options []RadioOption, selected Value[string], onSelect func(string)) Component {
	items := make([]stripe.Button, len(options))
	for i, o := range options {
		items[i] = stripe.Button{ID: o.ID, Label: o.Label}
	}
	return nativeFactory(func(_ painters) widget.Widget {
		w := stripe.New(stripe.TopItems(items...), stripe.ShowLabels(true), stripe.Width(85), stripe.ActiveID(selected.Get()),
			stripe.OnSelect(func(id string) {
				selected.Set(id)
				if onSelect != nil {
					onSelect(id)
				}
			}))
		return &liveStripe{Widget: w, selected: selected}
	})
}

type liveStripe struct {
	*stripe.Widget
	selected state.ReadonlySignal[string]
}

func (s *liveStripe) Mount(ctx widget.Context) {
	stop := s.selected.SubscribeForever(func(id string) {
		s.SetActiveID(id)
		ctx.Invalidate()
	})
	s.AddBinding(unsubscribeBinding(stop))
}

// Dock places a tool panel on the left or right side of the main content.
func Dock(center, panel Component, title string, right bool) Component {
	return composition{[]Component{center, panel}, func(p painters, children []widget.Widget) widget.Widget {
		host := docking.NewHost(docking.CenterContent(children[0]), docking.PainterOpt(material3.DockingPainter{Theme: p.material}))
		zone := docking.Left
		if right {
			zone = docking.Right
		}
		host.Dock(docking.NewPanel(docking.PanelTitle(title), docking.PanelContent(children[1])), zone)
		return host
	}}
}

// SettingsPanel groups editable settings with Apply and Reset actions.
func SettingsPanel(content Component, apply, reset func()) Component {
	return Panel().Gap(10).Children(content, Row().Gap(8).Children(Button("Apply").Primary().OnClick(apply),
		Button("Reset").Secondary().OnClick(reset)))
}

// WizardStep describes a step and the validation required before leaving it.
type WizardStep struct {
	Title    string
	Content  Component
	Validate func() error
}

// Wizard displays one step at a time and validates forward navigation.
func Wizard(step Value[int], steps []WizardStep, onStep func(int), finish, cancel func()) Component {
	if len(steps) == 0 {
		return Label("No wizard steps.")
	}
	status := NewValue("")
	var region *Region
	var view func() Component
	move := func(index int) {
		step.Set(index)
		status.Set("")
		if err := region.Replace(view()); err != nil {
			status.Set(err.Error())
			return
		}
		if onStep != nil {
			onStep(index)
		}
	}
	view = func() Component {
		index := min(len(steps)-1, max(0, step.Get()))
		item := steps[index]
		next := "Next"
		if index == len(steps)-1 {
			next = "Finish"
		}
		forward := func() {
			if item.Validate != nil {
				if err := item.Validate(); err != nil {
					status.Set(err.Error())
					return
				}
			}
			if index == len(steps)-1 {
				status.Set("")
				if finish != nil {
					finish()
				}
				return
			}
			move(index + 1)
		}
		return Panel().Gap(10).Children(Text(fmt.Sprintf("Step %d of %d · %s", index+1, len(steps), item.Title)).Bold(),
			item.Content, BoundLabel(status), Row().Gap(8).Children(
				Button("Back").Secondary().Disabled(index == 0).OnClick(func() { move(index - 1) }),
				Button(next).Primary().OnClick(forward),
				Button("Cancel").Secondary().OnClick(func() {
					move(0)
					if cancel != nil {
						cancel()
					}
				})))
	}
	region = NewRegion(view())
	return region
}

// MarkdownViewer displays headings, prose and fenced code as native text.
// Link markup stays inert so opening an external resource remains host-owned.
func MarkdownViewer(markdown string) Component {
	var rows []Component
	code := false
	for line := range strings.SplitSeq(markdown, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, "```") {
			code = !code
			continue
		}
		if code {
			rows = append(rows, Text(strings.ReplaceAll(line, "\t", "    ")).Monospace())
			continue
		}
		if line == "" {
			continue
		}
		if heading := strings.TrimLeft(line, "#"); heading != line && strings.HasPrefix(heading, " ") {
			rows = append(rows, Text(strings.TrimSpace(heading)).Bold())
			continue
		}
		rows = append(rows, Text(line))
	}
	return Column().Gap(5).Children(rows...)
}
