package yui

import (
	"slices"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// KanbanCard identifies a card and its current column.
type KanbanCard struct{ ID, Title, ColumnID string }

// KanbanBoard displays cards in stable columns. Drag or use Move to request a
// transition. The host approves it and publishes any updated cards.
func KanbanBoard(columns []RadioOption, cards state.ReadonlySignal[[]KanbanCard], move func(cardID, columnID string) error) Component {
	columns = slices.Clone(columns)
	status := NewValue("")
	active := NewValue("")
	destination := NewValue("")
	request := func(cardID, columnID string) {
		for _, card := range cards.Get() {
			if card.ID == cardID && card.ColumnID != columnID && move != nil {
				if err := move(cardID, columnID); err != nil {
					status.Set(err.Error())
					return
				}
				status.Set("")
				return
			}
		}
	}
	board := changingContent(cards, func(items []KanbanCard) Component {
		if len(columns) == 0 {
			return Text("No columns")
		}
		lanes := make([]*Pane, len(columns))
		content := make([]Component, 0, len(columns))
		for i, column := range columns {
			entries := []Component{Text(column.Label).Bold()}
			for _, card := range items {
				if card.ColumnID != column.ID {
					continue
				}
				entries = append(entries, kanbanButton(card.Title, func() { active.Set(card.ID); status.Set("") },
					func(pos geometry.Point) {
						for j, lane := range lanes {
							if lane != nil && lane.ScreenBounds().Contains(pos) {
								request(card.ID, columns[j].ID)
								return
							}
						}
					}))
			}
			panel := Box(BoxStyle{Height: 240, PaddingX: 8, PaddingY: 8, Gap: 6, Align: Stretch, Border: true}, Scroll().Children(entries...))
			content = append(content, composition{[]Component{panel}, func(_ painters, children []widget.Widget) widget.Widget {
				lanes[i] = Slot(children[0])
				return lanes[i]
			}})
		}
		return Grid(len(columns)).Gap(8).Children(content...)
	})
	name := TextFunc(func() string {
		for _, card := range cards.Get() {
			if card.ID == active.Get() {
				return "Selected: " + card.Title
			}
		}
		return "Select a card to move"
	}, Observe(active), Observe(cards))
	return Column().Gap(8).Children(board, name, Row().Gap(6).Children(Expanded(choiceDropdown("Move to column", columns, destination, nil)),
		Button("Move").Secondary().Small().OnClick(func() {
			if active.Get() == "" || destination.Get() == "" {
				status.Set("Choose a card and destination")
				return
			}
			request(active.Get(), destination.Get())
		})), BoundLabel(status))
}

func kanbanButton(title string, selectCard func(), drop func(geometry.Point)) Component {
	return nativeFactory(func(p painters) widget.Widget {
		card := &dragCard{Widget: button.New(button.TextOpt(title), button.SizeOpt(button.Small), button.VariantOpt(button.Outlined),
			button.PainterOpt(p.button), button.OnClick(selectCard))}
		var position geometry.Point
		card.drag = gesture.NewDragRecognizer(gesture.DragConfig{
			OnDragStart:  func(data gesture.DragStartDetails) { position = data.GlobalPosition },
			OnDragUpdate: func(data gesture.DragUpdateDetails) { position = data.GlobalPosition },
			OnDragEnd:    func(gesture.DragEndDetails) { drop(position) },
		})
		return card
	})
}

type dragCard struct {
	*button.Widget
	drag *gesture.DragRecognizer
}

func (c *dragCard) GestureHitTest(pos geometry.Point) []gesture.Recognizer {
	return append(c.Widget.GestureHitTest(pos), c.drag)
}

func (c *dragCard) Unmount() { c.drag.Dispose(); c.Widget.Unmount() }
