package business

import (
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"

	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gogpu/ui/widget"
)

func choiceDropdown(label string, choices []yui.RadioOption, selected yui.Value[string], onChange func(string)) yui.Component {
	choices = slices.Clone(choices)
	names := make([]string, len(choices))
	for i, item := range choices {
		names[i] = item.Label
	}
	index := yui.NewValue(-1)
	selectID := func(id string) {
		index.Set(slices.IndexFunc(choices, func(item yui.RadioOption) bool { return item.ID == id }))
	}
	selectID(selected.Get())
	dropdown := yui.DropdownWith(label, label, names, index, func(i int, _ string) {
		if i < 0 || i >= len(choices) {
			return
		}
		id := choices[i].ID
		selected.Set(id)
		if onChange != nil {
			onChange(id)
		}
	})
	return widgetutil.Watch(dropdown, selected, selectID)
}

// MultiSelect displays keyboard-operable choices and binds stable selected IDs.
func MultiSelect(label string, options []yui.RadioOption, selected yui.Value[[]string], onChange func([]string)) yui.Component {
	checked := make([]yui.Value[bool], len(options))
	items := []yui.Component{yui.Text(label).Bold()}
	for i, option := range options {
		checked[i] = yui.NewValue(slices.Contains(selected.Get(), option.ID))
		items = append(items, yui.CheckboxWith(option.Label, checked[i], yui.CheckboxOptions{OnChange: func(on bool) {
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
	return widgetutil.Watch(yui.Column().Gap(4).Children(items...), selected, func(ids []string) {
		for i, item := range options {
			checked[i].Set(slices.Contains(ids, item.ID))
		}
	})
}

// ChoiceSearch returns labeled options with stable IDs for the given query.
// Implementations should honor context cancellation.
type ChoiceSearch func(context.Context, string) ([]yui.RadioOption, error)

// AutoComplete debounces a host search and selects a result by ID.
// Query and selection are UI-thread values. The search runs on a worker.
func AutoComplete(a *yui.App, ctx context.Context, label string, query yui.Value[string], selected yui.Value[yui.RadioOption], search ChoiceSearch, onSelect func(yui.RadioOption)) yui.Component {
	return lookup(a, ctx, label, query, selected, search, onSelect, false)
}

// LookupField displays the selected lookup label and provides an explicit clear action.
func LookupField(a *yui.App, ctx context.Context, label string, query yui.Value[string], selected yui.Value[yui.RadioOption], search ChoiceSearch, onSelect func(yui.RadioOption)) yui.Component {
	return lookup(a, ctx, label, query, selected, search, onSelect, true)
}

func lookup(a *yui.App, ctx context.Context, label string, query yui.Value[string], selected yui.Value[yui.RadioOption], search ChoiceSearch, onSelect func(yui.RadioOption), clear bool) yui.Component {
	results := yui.NewValue([]yui.RadioOption(nil))
	status := yui.NewValue("")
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
	pick := func(option yui.RadioOption) {
		stop()
		query.Set("")
		results.Set(nil)
		status.Set("")
		selected.Set(option)
		if onSelect != nil {
			onSelect(option)
		}
	}
	body := []yui.Component{yui.TextField(label).Bind(query),
		yui.TextFunc(func() string { return selected.Get().Label }, yui.Observe(selected)), yui.BoundLabel(status),
		widgetutil.Dynamic(results, func(options []yui.RadioOption) yui.Component {
			var rows []yui.Component
			for _, option := range options {
				if option.ID != "" {
					rows = append(rows, yui.Button(option.Label).TextOnly().OnClick(func() { pick(option) }))
				}
			}
			return yui.Column().Gap(2).Children(rows...)
		})}
	if clear {
		body = append(body, yui.Button("Clear selection").TextOnly().Small().OnClick(func() { pick(yui.RadioOption{}) }))
	}
	return widgetutil.OnMount(yui.Column().Gap(5).Children(body...), func(widget.Context) func() {
		var end context.CancelFunc
		lifetime, end = context.WithCancel(ctx)
		change(query.Get())
		unsub := query.SubscribeForever(change)
		return func() { unsub(); end(); stop(); lifetime = nil }
	})
}

// FilterBar groups typed filter controls and delegates Apply and Reset to the host.
func FilterBar[T any](controls yui.Component, criteria yui.Value[T], defaults T, onChange func(T)) yui.Component {
	publish := func() {
		if onChange != nil {
			onChange(criteria.Get())
		}
	}
	return yui.Row().Gap(8).Children(yui.Expanded(controls), yui.Button("Apply filters").Secondary().Small().OnClick(publish),
		yui.Button("Reset filters").TextOnly().Small().OnClick(func() { criteria.Set(defaults); publish() }))
}

// MasterDetail displays a virtual master list and creates details for the selected ID.
func MasterDetail(options yui.ReadonlyValue[[]yui.RadioOption], selected yui.Value[string], detail func(string) yui.Component, onSelect func(string)) yui.Component {
	index := yui.NewValue(-1)
	labels := yui.NewValue([]string(nil))
	visibleID := yui.NewValue("")
	sync := func() {
		id := selected.Get()
		row := slices.IndexFunc(options.Get(), func(o yui.RadioOption) bool { return o.ID == id })
		index.Set(row)
		if row < 0 {
			id = ""
		}
		if visibleID.Get() != id {
			visibleID.Set(id)
		}
	}
	list := yui.List(labels, index, 32, func(i int) {
		items := options.Get()
		if i < 0 || i >= len(items) {
			return
		}
		selected.Set(items[i].ID)
		if onSelect != nil {
			onSelect(items[i].ID)
		}
	})
	listContent := widgetutil.Watch(list, options, func(items []yui.RadioOption) {
		names := make([]string, len(items))
		for i, item := range items {
			names[i] = item.Label
		}
		labels.Set(names)
		sync()
	})
	sync()
	selection := widgetutil.Dynamic(visibleID, func(id string) yui.Component {
		if id == "" || detail == nil {
			return yui.Text("Select an item")
		}
		return detail(id)
	})
	return widgetutil.Watch(yui.Split(listContent, selection, 130, 180, yui.NewValue(float32(.35))), selected, func(string) { sync() })
}

// Pagination binds a one-based page number and a live page count. A count of
// zero represents an empty result.
func Pagination(page yui.Value[int], count yui.ReadonlyValue[int], onChange func(int)) yui.Component {
	prev, next := yui.NewValue(false), yui.NewValue(false)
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
	status := yui.TextFunc(func() string {
		if count.Get() < 1 {
			return "No pages"
		}
		return fmt.Sprintf("Page %d of %d", max(1, min(count.Get(), page.Get())), count.Get())
	}, yui.Observe(page), yui.Observe(count))
	row := yui.Row().Gap(8).Align(yui.Center).Children(yui.Button("Previous").Secondary().Small().EnabledWhen(prev).OnClick(func() { move(-1) }),
		status, yui.Button("Next").Secondary().Small().EnabledWhen(next).OnClick(func() { move(1) }))
	return widgetutil.Watch(widgetutil.Watch(row, count, func(int) { refresh() }), page, func(int) { refresh() })
}
