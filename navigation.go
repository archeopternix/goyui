package yui

import (
	"context"
	"slices"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/docking"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/menu"
	"github.com/gogpu/ui/core/popover"
	"github.com/gogpu/ui/core/splitview"
	"github.com/gogpu/ui/core/stripe"
	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/devtools"
	"github.com/gogpu/ui/widget"
)

// TreeNode describes a selectable tree entry and its children.
type TreeNode struct {
	ID, Label string
	Expanded  bool
	Children  []TreeNode
}

func (n TreeNode) native() *treeview.TreeNode {
	node := &treeview.TreeNode{ID: n.ID, Label: n.Label, Expanded: n.Expanded}
	for _, child := range n.Children {
		node.Children = append(node.Children, child.native())
	}
	return node
}

type mappedSignal[S, T any] struct {
	source   state.ReadonlySignal[S]
	mapValue func(S) T
}

// MapValue projects an observable value without allocating a second signal.
func MapValue[S, T any](source ReadonlyValue[S], project func(S) T) ReadonlyValue[T] {
	return mappedSignal[S, T]{source, project}
}

func (m mappedSignal[S, T]) Get() T { return m.mapValue(m.source.Get()) }
func (m mappedSignal[S, T]) Subscribe(ctx context.Context, fn func(T)) state.Unsubscribe {
	return m.source.Subscribe(ctx, func(value S) { fn(m.mapValue(value)) })
}
func (m mappedSignal[S, T]) SubscribeForever(fn func(T)) state.Unsubscribe {
	return m.source.SubscribeForever(func(value S) { fn(m.mapValue(value)) })
}

// Tree displays a live hierarchy and reports selections by ID.
func Tree(label string, root state.ReadonlySignal[TreeNode], selected Value[string], onSelect func(string)) Component {
	return treeView(label, root, selected, onSelect, ViewSelection[string]{})
}

// TreeWithSelection highlights a set of nodes and reports selection gestures.
func TreeWithSelection(label string, root ReadonlyValue[TreeNode], cursor Value[string], selection ViewSelection[string]) Component {
	return treeView(label, root, cursor, nil, selection)
}

func treeView(label string, root ReadonlyValue[TreeNode], selected Value[string], onSelect func(string), selection ViewSelection[string]) Component {
	return nativeFactory(func(p painters) widget.Widget {
		var painter treeview.Painter = themedTree{p}
		var input *selectionInput[string]
		cursor := selected
		if selection.Contains != nil && selection.Choose != nil {
			input = &selectionInput[string]{Value: selected, options: selection}
			cursor = input
			painter = treeSelectionPainter{painter, selection.Contains, AppearanceContext{p}}
		}
		nodes := state.NewSignal(root.Get().native())
		tree := treeview.New(treeview.RootSignal(nodes),
			treeview.SelectedNodeSignal(cursor), treeview.ItemHeight(32), treeview.A11yLabel(label),
			treeview.SelectionModeOpt(treeview.SelectionSingle), treeview.PainterOpt(painter),
			treeview.OnSelect(func(n *treeview.TreeNode) {
				if onSelect != nil {
					onSelect(n.ID)
				}
			}))
		return &liveTree{Widget: tree, root: root, nodes: nodes, input: input}
	})
}

type liveTree struct {
	*treeview.Widget
	root  state.ReadonlySignal[TreeNode]
	nodes state.Signal[*treeview.TreeNode]
	input *selectionInput[string]
}

func (t *liveTree) Event(ctx widget.Context, e event.Event) bool {
	if t.input == nil {
		return t.Widget.Event(ctx, e)
	}
	return t.input.handle(ctx, e, t, t.Widget, func() { t.SetNeedsRedraw(true) })
}

func (t *liveTree) Mount(ctx widget.Context) {
	t.Widget.Mount(ctx)
	stop := t.root.SubscribeForever(func(root TreeNode) { t.nodes.Set(root.native()) })
	t.AddBinding(unsubscribeBinding(stop))
}

// The tree also handles mouse presses directly. Use that path so menu
// overlays receive pointer events before an underlying tree row can select.
func (*liveTree) GestureHitTest(geometry.Point) []gesture.Recognizer { return nil }

// Split creates independently resizable left and right panels.
func Split(left, right Component, minLeft, minRight int, ratio Value[float32]) Component {
	return composition{[]Component{left, right}, func(p painters, children []widget.Widget) widget.Widget {
		return &horizontalSplit{splitview.New(splitview.First(children[0]), splitview.Second(children[1]),
			splitview.MinFirst(float32(minLeft)), splitview.MinSecond(float32(minRight)), splitview.RatioSignal(ratio),
			splitview.PainterOpt(themedSplit{p}))}
	}}
}

type horizontalSplit struct{ *splitview.Widget }

// Only the divider claims drags so nested panels receive their own gestures.
func (s *horizontalSplit) GestureHitTest(pos geometry.Point) []gesture.Recognizer {
	first, ok1 := s.FirstPanel().(interface{ Bounds() geometry.Rect })
	second, ok2 := s.SecondPanel().(interface{ Bounds() geometry.Rect })
	if !ok1 || !ok2 || pos.X < first.Bounds().Max.X || pos.X >= second.Bounds().Min.X {
		return nil
	}
	return s.Widget.GestureHitTest(pos)
}

// Tab describes one labeled view. Disabled tabs may omit content.
type Tab struct {
	Label    string
	Content  Component
	Disabled bool
}

// Tabs displays selectable views bound to their selected index.
func Tabs(tabs []Tab, selected Value[int], onSelect func(int)) Component {
	tabs = slices.Clone(tabs)
	var nodes []Component
	for _, tab := range tabs {
		if tab.Content != nil {
			nodes = append(nodes, tab.Content)
		}
	}
	return composition{nodes, func(p painters, children []widget.Widget) widget.Widget {
		native := make([]tabview.Tab, len(tabs))
		next := 0
		for i, t := range tabs {
			native[i] = tabview.Tab{Label: t.Label, Disabled: t.Disabled}
			if t.Content != nil {
				native[i].Content = children[next]
				next++
			}
		}
		return tabview.New(native, tabview.SelectedSignalOpt(selected), tabview.OnSelect(onSelect),
			tabview.PainterOpt(controlPainter{p}))
	}}
}

// MenuItem describes a menu command or nested submenu.
type MenuItem struct {
	Label    string
	Action   func()
	Children []MenuItem
}

func (m MenuItem) nativeItems() []menu.MenuItem {
	items := make([]menu.MenuItem, 0, len(m.Children))
	for _, item := range m.Children {
		if len(item.Children) > 0 {
			items = append(items, menu.SubMenu(item.Label, item.nativeItems()...))
		} else {
			items = append(items, menu.Item(item.Label, "", item.Action))
		}
	}
	return items
}

// MenuBar groups commands into top-level menus.
func MenuBar(menus ...MenuItem) Component {
	native := make([]menu.TopMenu, 0, len(menus))
	for _, group := range menus {
		native = append(native, menu.BarMenu(group.Label, group.nativeItems()...))
	}
	return nativeFactory(func(p painters) widget.Widget {
		return menu.NewBar(slices.Clone(native), menu.PainterOpt(themedMenu{p}))
	})
}

// ToolAction describes a toolbar command.
type ToolAction struct {
	Label  string
	Action func()
}

// Toolbar displays compact mouse and keyboard commands.
func Toolbar(height int, actions ...ToolAction) Component {
	actions = slices.Clone(actions)
	return nativeFactory(func(p painters) widget.Widget {
		items := make([]widget.Widget, 0, len(actions))
		for _, action := range actions {
			items = append(items, button.New(button.TextOpt(action.Label), button.VariantOpt(button.TextOnly),
				button.SizeOpt(button.Small), button.PainterOpt(controlPainter{p}), button.OnClick(action.Action)))
		}
		return primitives.HBox(items...).Gap(2).Height(float32(height)).CrossAlign(primitives.CrossAxisCenter)
	})
}

// Stripe creates a labeled side navigation strip.
func Stripe(options []RadioOption, selected Value[string], onSelect func(string)) Component {
	items := make([]stripe.Button, len(options))
	for i, o := range options {
		items[i] = stripe.Button{ID: o.ID, Label: o.Label}
	}
	return nativeFactory(func(p painters) widget.Widget {
		w := stripe.New(stripe.TopItems(items...), stripe.ShowLabels(true), stripe.Width(85), stripe.ActiveID(selected.Get()),
			stripe.PainterOpt(themedStripe{p}),
			stripe.OnSelect(func(id string) {
				selected.Set(id)
				if onSelect != nil {
					onSelect(id)
				}
			}))
		return &liveStripe{Widget: w, selected: selected}
	})
}

type themedStripe struct{ painters }

func (p themedStripe) PaintBackground(canvas widget.Canvas, bounds geometry.Rect) {
	style := p.current()
	switch {
	case style.devtools != nil:
		devtools.StripePainter{Theme: style.devtools}.PaintBackground(canvas, bounds)
	case style.tokens.Profile == Windows11:
		canvas.DrawRect(bounds, style.tokens.Surface)
		canvas.DrawRect(geometry.NewRect(bounds.Max.X-1, bounds.Min.Y, 1, bounds.Height()), style.tokens.Divider)
	default:
		stripe.DefaultPainter{}.PaintBackground(canvas, bounds)
	}
}

func (p themedStripe) PaintButton(canvas widget.Canvas, state stripe.ButtonPaintState) {
	style := p.current()
	if style.devtools != nil {
		devtools.StripePainter{Theme: style.devtools}.PaintButton(canvas, state)
		return
	}
	if style.tokens.Profile != Windows11 {
		stripe.DefaultPainter{}.PaintButton(canvas, state)
		return
	}
	tokens := style.tokens
	bg := tokens.Surface
	if state.Active {
		bg = tokens.Selection
	}
	switch {
	case state.Pressed:
		bg = bg.Lerp(tokens.Text, .18)
	case state.Hovered:
		bg = bg.Lerp(tokens.Text, .08)
	}
	canvas.DrawRoundRect(state.Bounds, bg, tokens.ControlRadius)
	if state.Active {
		canvas.DrawRect(geometry.NewRect(state.Bounds.Min.X, state.Bounds.Min.Y+4, 2, max(0, state.Bounds.Height()-8)), tokens.Accent)
	}
	if state.ShowLabel {
		canvas.PushClip(state.Bounds)
		canvas.DrawText(state.Label, state.Bounds, 12, tokens.Text, false, widget.TextAlignCenter)
		canvas.PopClip()
	}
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
		host := docking.NewHost(docking.CenterContent(children[0]), docking.PainterOpt(themedDocking{p}))
		zone := docking.Left
		if right {
			zone = docking.Right
		}
		host.Dock(docking.NewPanel(docking.PanelTitle(title), docking.PanelContent(children[1])), zone)
		return host
	}}
}

// Collapsible creates a section with a bound expanded state.
func Collapsible(title string, expanded Value[bool], content Component, onToggle func(bool)) Component {
	return composition{[]Component{content}, func(p painters, children []widget.Widget) widget.Widget {
		return collapsible.New(collapsible.Title(title), collapsible.ExpandedSignal(expanded), collapsible.Content(children[0]),
			collapsible.OnToggle(onToggle), collapsible.PainterOpt(themedCollapsible{p}))
	}}
}

// Popover anchors dismissible content to a trigger component.
func Popover(label string, content Component, onShow, onHide func()) Component {
	return composition{[]Component{content}, func(p painters, children []widget.Widget) widget.Widget {
		view := &anchoredPopover{}
		view.Widget = button.New(button.TextOpt(label), button.VariantOpt(button.Outlined), button.SizeOpt(button.Small),
			button.PainterOpt(controlPainter{p}), button.OnClick(func() {
				if view.ctx != nil {
					view.overlay.Toggle(view.ctx)
				}
			}))
		view.overlay = popover.NewPopover(popover.TriggerWidget(view.Widget), popover.Content(children[0]), popover.ContentSize(270, 100),
			popover.OnShow(onShow), popover.OnHide(onHide), popover.PainterOpt(themedPopover{p}))
		return view
	}}
}

type anchoredPopover struct {
	*button.Widget
	overlay *popover.Popover
	ctx     widget.Context
}

func (p *anchoredPopover) Mount(ctx widget.Context) {
	p.ctx = ctx
	p.Widget.Mount(ctx)
}

func (p *anchoredPopover) Unmount() {
	if p.ctx != nil {
		p.overlay.Hide(p.ctx)
		p.ctx = nil
	}
	p.overlay.Unmount()
	p.Widget.Unmount()
}

// List displays a virtualized list of text rows with a single selection.
func List(rows state.ReadonlySignal[[]string], selected Value[int], rowHeight int, onSelect func(int)) Component {
	return listView(rows, selected, rowHeight, onSelect, ViewSelection[int]{})
}

// ListWithSelection highlights a set of rows and reports selection gestures.
func ListWithSelection(rows ReadonlyValue[[]string], cursor Value[int], rowHeight int, selection ViewSelection[int]) Component {
	return listView(rows, cursor, rowHeight, nil, selection)
}

func listView(rows ReadonlyValue[[]string], selected Value[int], rowHeight int, onSelect func(int), selection ViewSelection[int]) Component {
	return nativeFactory(func(p painters) widget.Widget {
		var painter listview.Painter = themedList{p}
		var input *selectionInput[int]
		cursor := selected
		if selection.Contains != nil && selection.Choose != nil {
			input = &selectionInput[int]{Value: selected, options: selection, empty: -1}
			cursor = input
			painter = listSelectionPainter{painter, selection.Contains, AppearanceContext{p}}
		}
		list := listview.New(listview.ItemCountReadonlySignal(mappedSignal[[]string, int]{rows, func(s []string) int { return len(s) }}),
			listview.FixedItemHeight(float32(rowHeight)), listview.PainterOpt(painter),
			listview.SelectionModeOpt(listview.SelectionSingle), listview.SelectedIndexSignal(cursor),
			listview.BuildItem(func(item listview.ItemContext) widget.Widget {
				records := rows.Get()
				if item.Index < 0 || item.Index >= len(records) {
					return primitives.Text("")
				}
				return primitives.Box(primitives.Text(records[item.Index]).FontFamily("Consolas").FontSize(12)).PaddingLeft(6)
			}), listview.OnSelectionChange(onSelect))
		return &liveList{Widget: list, rows: rows, input: input}
	})
}

type liveList struct {
	*listview.Widget
	rows  state.ReadonlySignal[[]string]
	input *selectionInput[int]
}

func (l *liveList) Event(ctx widget.Context, e event.Event) bool {
	if l.input == nil {
		return l.Widget.Event(ctx, e)
	}
	return l.input.handle(ctx, e, l, l.Widget, l.InvalidateData)
}

type unsubscribeBinding state.Unsubscribe

func (u unsubscribeBinding) Unbind() { u() }

func (l *liveList) Mount(ctx widget.Context) {
	l.Widget.Mount(ctx)
	stop := l.rows.SubscribeForever(func(_ []string) { l.InvalidateData(); ctx.Invalidate() })
	l.AddBinding(unsubscribeBinding(stop))
}
