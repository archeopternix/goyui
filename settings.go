package yui

import "fmt"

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
