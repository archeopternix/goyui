package yui

import (
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
)

// Alert displays an informational native dialog on the UI thread.
func (a *App) Alert(title, message string) {
	a.AlertWithOptions(title, message, DialogOptions{})
}

// AlertWithOptions displays a message with configurable dismissal.
func (a *App) AlertWithOptions(title, message string, dismissal DialogOptions) {
	style := a.contentStyle
	if style.material == nil {
		_, style, _ = Fluent.resolve()
	}
	options := append(dismissal.native(), dialog.Title(title), dialog.MaxWidth(420),
		dialog.Actions(dialog.Action{Label: "Close", Default: true}),
		dialog.PainterOpt(material3.DialogPainter{Theme: style.material}))
	if message != "" {
		options = append(options, dialog.Content(primitives.Text(message)))
	}
	dialog.New(options...).Show(a.Context())
}

// DialogAction describes a button in a GoYUI dialog.
type DialogAction struct {
	Label   string
	Default bool
	Action  func()
}

// DialogOptions controls how a modal dialog can be dismissed.
type DialogOptions struct {
	KeepOpenOnBackdrop bool
	DisableEscape      bool
}

func (o DialogOptions) native() []dialog.Option {
	return []dialog.Option{dialog.DismissibleOpt(!o.KeepOpenOnBackdrop), dialog.EscapeToCloseOpt(!o.DisableEscape)}
}

// ShowDialog displays a dialog with custom content and actions on the UI thread.
func (a *App) ShowDialog(title string, content Component, onClose func(), actions ...DialogAction) error {
	return a.ShowDialogWithOptions(title, content, DialogOptions{}, onClose, actions...)
}

// ShowDialogWithOptions displays a modal dialog with configurable dismissal.
func (a *App) ShowDialogWithOptions(title string, content Component, options DialogOptions, onClose func(), actions ...DialogAction) error {
	style := a.contentStyle
	if style.material == nil {
		var err error
		_, style, err = a.design.resolve()
		if err != nil {
			return err
		}
	}
	body, err := buildContent(content, style)
	if err != nil {
		return err
	}
	choices := make([]dialog.Action, len(actions))
	for i, action := range actions {
		choices[i] = dialog.Action{Label: action.Label, Default: action.Default, OnClick: action.Action}
	}
	native := append(options.native(), dialog.Title(title), dialog.Content(body), dialog.Actions(choices...), dialog.OnClose(onClose),
		dialog.PainterOpt(material3.DialogPainter{Theme: style.material}))
	dialog.New(native...).Show(a.Context())
	return nil
}

// Confirm asks a question and reports the result once, including dismissal.
func (a *App) Confirm(title, message string, result func(bool)) error {
	return a.ConfirmWithOptions(title, message, DialogOptions{}, result)
}

// ConfirmWithOptions reports the result once, using the given dismissal rules.
func (a *App) ConfirmWithOptions(title, message string, options DialogOptions, result func(bool)) error {
	responded := false
	resolve := func(yes bool) {
		if responded {
			return
		}
		responded = true
		if result != nil {
			result(yes)
		}
	}
	return a.ShowDialogWithOptions(title, Text(message), options, func() { resolve(false) }, DialogAction{Label: "Cancel", Action: func() { resolve(false) }},
		DialogAction{Label: "Confirm", Default: true, Action: func() { resolve(true) }})
}
