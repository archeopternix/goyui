package yui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

func observeComponent[T any](content Component, value state.ReadonlySignal[T], change func(T)) Component {
	return composition{[]Component{content}, func(_ painters, children []widget.Widget) widget.Widget {
		return &mountedPane{Pane: Slot(children[0]), watch: func(_ *Pane, _ widget.Context) widget.Unbinder {
			change(value.Get())
			return unsubscribeBinding(value.SubscribeForever(change))
		}}
	}}
}

func choiceDropdown(label string, choices []RadioOption, selected Value[string], onChange func(string)) Component {
	choices = slices.Clone(choices)
	names := make([]string, len(choices))
	for i, item := range choices {
		names[i] = item.Label
	}
	index := NewValue(-1)
	selectID := func(id string) {
		index.Set(slices.IndexFunc(choices, func(item RadioOption) bool { return item.ID == id }))
	}
	selectID(selected.Get())
	dropdown := DropdownWith(label, label, names, index, func(i int, _ string) {
		if i < 0 || i >= len(choices) {
			return
		}
		id := choices[i].ID
		selected.Set(id)
		if onChange != nil {
			onChange(id)
		}
	})
	return observeComponent(dropdown, selected, selectID)
}

// MultiSelect displays keyboard-operable choices and binds stable selected IDs.
func MultiSelect(label string, options []RadioOption, selected Value[[]string], onChange func([]string)) Component {
	checked := make([]Value[bool], len(options))
	items := []Component{Text(label).Bold()}
	for i, option := range options {
		checked[i] = NewValue(slices.Contains(selected.Get(), option.ID))
		items = append(items, CheckboxWith(option.Label, checked[i], CheckboxOptions{OnChange: func(on bool) {
			next := slices.Clone(selected.Get())
			if on && !slices.Contains(next, option.ID) {
				next = append(next, option.ID)
			}
			if !on {
				next = slices.DeleteFunc(next, func(id string) bool { return id == option.ID })
			}
			selected.Set(next)
			if onChange != nil {
				onChange(slices.Clone(next))
			}
		}}))
	}
	options = slices.Clone(options)
	return observeComponent(Column().Gap(4).Children(items...), selected, func(ids []string) {
		for i, item := range options {
			checked[i].Set(slices.Contains(ids, item.ID))
		}
	})
}

// ChoiceSearch returns labeled options with stable IDs for the given query.
// Implementations should honor context cancellation.
type ChoiceSearch func(context.Context, string) ([]RadioOption, error)

// AutoComplete debounces a host search and selects a result by ID.
// Query and selection are UI-thread values. The search runs on a worker.
func (a *App) AutoComplete(ctx context.Context, label string, query Value[string], selected Value[RadioOption], search ChoiceSearch, onSelect func(RadioOption)) Component {
	return a.lookup(ctx, label, query, selected, search, onSelect, false)
}

// LookupField displays the selected lookup label and provides an explicit clear action.
func (a *App) LookupField(ctx context.Context, label string, query Value[string], selected Value[RadioOption], search ChoiceSearch, onSelect func(RadioOption)) Component {
	return a.lookup(ctx, label, query, selected, search, onSelect, true)
}

func (a *App) lookup(ctx context.Context, label string, query Value[string], selected Value[RadioOption], search ChoiceSearch, onSelect func(RadioOption), clear bool) Component {
	results := NewValue([]RadioOption(nil))
	status := NewValue("")
	var cancel context.CancelFunc
	var timer *time.Timer
	var lifetime context.Context
	stop := func() {
		if cancel != nil {
			cancel()
		}
		if timer != nil {
			timer.Stop()
		}
	}
	change := func(text string) {
		stop()
		status.Set("")
		results.Set(nil)
		text = strings.TrimSpace(text)
		if text == "" || search == nil || lifetime == nil {
			return
		}
		request, done := context.WithCancel(lifetime)
		cancel = done
		timer = time.AfterFunc(180*time.Millisecond, func() {
			options, err := search(request, text)
			_ = a.Post(request, func() {
				if request.Err() != nil {
					return
				}
				if err != nil {
					status.Set(err.Error())
					return
				}
				options = options[:min(25, len(options))]
				results.Set(slices.Clone(options))
				if len(options) == 0 {
					status.Set("No matches")
				}
			})
		})
	}
	pick := func(option RadioOption) {
		stop()
		query.Set("")
		results.Set(nil)
		status.Set("")
		selected.Set(option)
		if onSelect != nil {
			onSelect(option)
		}
	}
	body := []Component{TextField(label).Bind(query),
		TextFunc(func() string { return selected.Get().Label }, Observe(selected)), BoundLabel(status),
		changingContent(results, func(options []RadioOption) Component {
			var rows []Component
			for _, option := range options {
				if option.ID != "" {
					rows = append(rows, Button(option.Label).TextOnly().OnClick(func() { pick(option) }))
				}
			}
			return Column().Gap(2).Children(rows...)
		})}
	if clear {
		body = append(body, Button("Clear selection").TextOnly().Small().OnClick(func() { pick(RadioOption{}) }))
	}
	return composition{[]Component{Column().Gap(5).Children(body...)}, func(_ painters, children []widget.Widget) widget.Widget {
		return &mountedPane{Pane: Slot(children[0]), watch: func(_ *Pane, _ widget.Context) widget.Unbinder {
			var end context.CancelFunc
			lifetime, end = context.WithCancel(ctx)
			change(query.Get())
			unsub := query.SubscribeForever(change)
			return unsubscribeBinding(func() { unsub(); end(); stop(); lifetime = nil })
		}}
	}}
}

// FilterBar groups typed filter controls and delegates Apply and Reset to the host.
func FilterBar[T any](controls Component, criteria Value[T], defaults T, onChange func(T)) Component {
	publish := func() {
		if onChange != nil {
			onChange(criteria.Get())
		}
	}
	return Row().Gap(8).Children(Expanded(controls), Button("Apply filters").Secondary().Small().OnClick(publish),
		Button("Reset filters").TextOnly().Small().OnClick(func() { criteria.Set(defaults); publish() }))
}

// MasterDetail displays a virtual master list and creates details for the selected ID.
func MasterDetail(options state.ReadonlySignal[[]RadioOption], selected Value[string], detail func(string) Component, onSelect func(string)) Component {
	index := NewValue(-1)
	labels := NewValue([]string(nil))
	visibleID := NewValue("")
	sync := func() {
		id := selected.Get()
		row := slices.IndexFunc(options.Get(), func(o RadioOption) bool { return o.ID == id })
		index.Set(row)
		if row < 0 {
			id = ""
		}
		if visibleID.Get() != id {
			visibleID.Set(id)
		}
	}
	list := List(labels, index, 32, func(i int) {
		items := options.Get()
		if i < 0 || i >= len(items) {
			return
		}
		selected.Set(items[i].ID)
		if onSelect != nil {
			onSelect(items[i].ID)
		}
	})
	listContent := observeComponent(list, options, func(items []RadioOption) {
		names := make([]string, len(items))
		for i, item := range items {
			names[i] = item.Label
		}
		labels.Set(names)
		sync()
	})
	sync()
	selection := changingContent(visibleID, func(id string) Component {
		if id == "" || detail == nil {
			return Text("Select an item")
		}
		return detail(id)
	})
	return observeComponent(Split(listContent, selection, 130, 180, NewValue(float32(.35))), selected, func(string) { sync() })
}

// Pagination binds a one-based page number and a live page count. A count of
// zero represents an empty result.
func Pagination(page Value[int], count state.ReadonlySignal[int], onChange func(int)) Component {
	prev, next := NewValue(false), NewValue(false)
	refresh := func() {
		total := max(0, count.Get())
		current := 0
		if total > 0 {
			current = min(total, max(1, page.Get()))
		}
		if current != page.Get() {
			page.Set(current)
		}
		prev.Set(current > 1)
		next.Set(current < total)
	}
	move := func(step int) {
		if count.Get() < 1 {
			return
		}
		number := min(count.Get(), max(1, page.Get()+step))
		if number == page.Get() {
			return
		}
		page.Set(number)
		if onChange != nil {
			onChange(number)
		}
	}
	status := TextFunc(func() string {
		if count.Get() < 1 {
			return "No pages"
		}
		return fmt.Sprintf("Page %d of %d", max(1, min(count.Get(), page.Get())), count.Get())
	}, Observe(page), Observe(count))
	row := Row().Gap(8).Align(Center).Children(Button("Previous").Secondary().Small().EnabledWhen(prev).OnClick(func() { move(-1) }),
		status, Button("Next").Secondary().Small().EnabledWhen(next).OnClick(func() { move(1) }))
	return observeComponent(observeComponent(row, count, func(int) { refresh() }), page, func(int) { refresh() })
}
