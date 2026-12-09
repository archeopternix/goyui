package yui

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"
)

// NotificationSeverity controls the accent of a notification.
type NotificationSeverity uint8

const (
	// NotificationInfo uses a blue accent.
	NotificationInfo NotificationSeverity = iota + 1
	// NotificationWarning uses a yellow accent.
	NotificationWarning
	// NotificationError uses a red accent.
	NotificationError
)

// Notification displays a message with optional acknowledge and dismiss actions.
func Notification(title, message string, acknowledge, dismiss func()) Component {
	return NotificationWithSeverity(0, title, message, acknowledge, dismiss)
}

// NotificationWithSeverity displays a message with a severity accent.
func NotificationWithSeverity(severity NotificationSeverity, title, message string, acknowledge, dismiss func()) Component {
	var actions []Component
	if acknowledge != nil {
		actions = append(actions, Button("Acknowledge").Small().Secondary().OnClick(acknowledge))
	}
	if dismiss != nil {
		actions = append(actions, Button("Dismiss").Small().Secondary().OnClick(dismiss))
	}
	content := []Component{Text(title).Bold(), Text(message), Row().Gap(8).Children(actions...)}
	if severity < NotificationInfo || severity > NotificationError {
		return Panel().Gap(8).Children(content...)
	}
	return composition{content, func(p painters, children []widget.Widget) widget.Widget {
		return newThemedBox(primitives.VBox(children...).Gap(8), p, func(box *primitives.BoxWidget, style AppearanceSnapshot) {
			accent := style.Accent
			switch severity {
			case NotificationWarning:
				accent = style.Warning
			case NotificationError:
				accent = style.Error
			}
			if accent.A == 0 || style.HighContrast {
				accent = style.Outline
			}
			box.Padding(style.PanelPadding).Rounded(style.PanelRadius).Background(style.Surface.Lerp(accent, .12)).
				BorderStyle(1, accent)
		})
	}}
}

// Toast displays a short message with a manual dismiss action.
func Toast(message string, dismiss func()) Component {
	return Panel().Children(Row().Gap(8).Align(Center).Children(Text(message), Button("Dismiss").Small().Secondary().OnClick(dismiss)))
}
