package business

import (
	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/internal/widgetutil"

	"slices"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/gesture"
	"github.com/gogpu/ui/widget"
)

// KanbanCard identifies a card and its current column.
type KanbanCard struct{ ID, Title, ColumnID string }

// KanbanBoard displays cards in stable columns. Drag or use Move to request a
// transition. The host approves it and publishes any updated cards.
func KanbanBoard(columns []yui.RadioOption, cards yui.ReadonlyValue[[]KanbanCard], move func(cardID, columnID string) error) yui.Component {
	columns = slices.Clone(columns)
	status := yui.NewValue("")
	active := yui.NewValue("")
	destination := yui.NewValue("")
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
	board := widgetutil.Dynamic(cards, func(items []KanbanCard) yui.Component {
		if len(columns) == 0 {
			return yui.Text("No columns")
		}
		lanes := make([]*yui.Pane, len(columns))
		content := make([]yui.Component, 0, len(columns))
		for i, column := range columns {
			entries := []yui.Component{yui.Text(column.Label).Bold()}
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
			panel := yui.Box(yui.BoxStyle{Height: 240, PaddingX: 8, PaddingY: 8, Gap: 6, Align: yui.Stretch, Border: true}, yui.Scroll().Children(entries...))
			content = append(content, yui.WrapNative(panel, func(child widget.Widget) widget.Widget {
				lanes[i] = yui.Slot(child)
				return lanes[i]
			}))
		}
		return yui.Grid(len(columns)).Gap(8).Children(content...)
	})
	name := yui.TextFunc(func() string {
		for _, card := range cards.Get() {
			if card.ID == active.Get() {
				return "Selected: " + card.Title
			}
		}
		return "Select a card to move"
	}, yui.Observe(active), yui.Observe(cards))
	return yui.Column().Gap(8).Children(board, name, yui.Row().Gap(6).Children(yui.Expanded(choiceDropdown("Move to column", columns, destination, nil)),
		yui.Button("Move").Secondary().Small().OnClick(func() {
			if active.Get() == "" || destination.Get() == "" {
				status.Set("Choose a card and destination")
				return
			}
			request(active.Get(), destination.Get())
		})), yui.BoundLabel(status))
}

func kanbanButton(title string, selectCard func(), drop func(geometry.Point)) yui.Component {
	return yui.WrapNative(yui.Button(title).Small().Secondary().OnClick(selectCard), func(child widget.Widget) widget.Widget {
		card := &dragCard{Widget: child.(*button.Widget)}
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
