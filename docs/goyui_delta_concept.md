# Multi-step forms and review lists

Use `Wizard` for standard Back, Next, Finish, and Cancel actions. Choose `Stepper` when your application decides when to advance, for example after a file check or confirmation. Its current step is a zero-based value. It displays the labels and progress while your buttons control navigation.

## Keep actions visible

This example keeps the step indicator and buttons in place while the middle of the window scrolls. It uses the `yui` import from the [quickstart](../README.md#fluent-go-quickstart).

```go
func runReview() error {
	step := yui.NewValue(0)
	name := yui.NewValue("")
	canGoBack := yui.NewValue(false)
	canReview := yui.NewValue(false)
	entry := func() yui.Component {
		return yui.TextField("File name").Bind(name).OnChange(func(text string) {
			canReview.Set(text != "")
		})
	}
	content := yui.NewRegion(entry())
	app := yui.New()

	show := func(index int, page yui.Component) {
		if err := content.Replace(page); err != nil {
			app.ShowError("Change page", err)
			return
		}
		step.Set(index)
		canGoBack.Set(index == 1)
		canReview.Set(index == 0 && name.Get() != "")
	}

	back := yui.Button("Back").Secondary().EnabledWhen(canGoBack).OnClick(func() {
		show(0, entry())
	})
	next := yui.Button("Review").Primary().EnabledWhen(canReview).OnClick(func() {
		show(1, yui.Text(name.Get()).MiddleEllipsis())
	})

	return app.RunWindow(yui.Window("File review").
		Size(720, 520).MinSize(480, 360).Padding(16).Gap(12).
		Children(
			yui.Stepper([]string{"Name", "Review"}, step),
			yui.Expanded(yui.Scroll().Children(content)),
			yui.Separator(),
			yui.Row().Children(back, yui.Expanded(yui.Text("")), next),
		))
}
```

Keep bound values outside the page so entries survive a trip back. Use `EnabledWhen` to disable actions until their prerequisites are met. `Primary()` gives a button visual emphasis. It does not assign a window-wide Enter shortcut.

`MinSize` also works when a picker has already initialized the window. On Windows, the minimum includes the frame and title bar. Allow space for both when choosing a size.

## Show optional values and long paths

`TrailingHint` displays guidance beside a field without adding it to the value. Observe the same value in `TextFunc` to update a preview as the user types.

```go
suffix := yui.NewValue("")
field := yui.TextField("Filename suffix").Bind(suffix).TrailingHint("(optional)")
preview := yui.TextFunc(func() string {
	return "Preview: report" + suffix.Get() + ".pdf"
}, yui.Observe(suffix)).MiddleEllipsis()
```

`MiddleEllipsis()` keeps the filename visible when space allows. Hover over shortened text to see the full value. Add `OnActivate` to make the path clickable and keyboard accessible.

## Choose a button or status control

| Goal | API |
|---|---|
| Put an image beside an action | Use `yui.Button("Browse…").Icon(img).Style(yui.ButtonStyle{IconSize: 22, Gap: 10})` with an `image.Image`. Set `Above: true` to put it above the label. |
| Preserve image colors | Set `FullColor: true`. By default, the button tints the image using its foreground color and preserves transparency. |
| Show only an icon | Set `IconOnly: true` and supply a meaningful button label for the tooltip and accessible name. |
| Show a passive status | Use `yui.StatusChip("Verified", yui.StatusSuccess, nil)`. A passive chip stays out of the Tab order. Other tones are `StatusNeutral`, `StatusWarning`, and `StatusError`. |
| Let users review a warning | Pass a callback as the third argument to `StatusChip`. Use `BoundStatusChip` when the label and tone can change. |
| Show progress beside a percentage | Give `ProgressBarWithLabel(progress, false)` a value from 0 to 1 and display the percentage separately with `TextFunc`. |

For a file drop area, use `BoxStyle{Surface: yui.AccentTint, Dashed: true, Radius: 16}`. The border is visual. Use a file picker’s `AcceptWindowDrops` to receive files and keep a Browse button available for keyboard users.

## Review a long list

Use `VirtualRows` for a large read-only list with fixed-height rows. Give the list a bounded height and use the same column layout for its header, preview, and full list. This example takes a slice of paths and leaves enough room for each status chip.

```go
func showFiles(app *yui.App, paths []string) error {
	rows := yui.VirtualRows("Files", len(paths), 36, func(i int) yui.Component {
		return yui.Row().Gap(8).Children(
			yui.Expanded(yui.Text(paths[i]).MiddleEllipsis()),
			yui.StatusChip("Pending", yui.StatusNeutral, nil),
		)
	})
	return app.ShowDialogWithOptions("Files",
		yui.Box(yui.BoxStyle{Height: 260, Align: yui.Stretch}, rows),
		yui.DialogOptions{Scrollable: true}, nil,
		yui.DialogAction{Label: "Close", Default: true},
	)
}
```

Keep the paths stable while the dialog is open. Prepare file information before displaying the list. For background checks, send progress updates to the UI thread with `app.Post` and handle any error it returns.

Explore **Dialogs and feedback** in [GoYUI Studio](../examples/showcase/README.md) or see [Window appearance and accessibility](codex-native-look-and-feel-modernization.md) for colors and sizing.
