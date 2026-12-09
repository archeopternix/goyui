package yui

import "github.com/archeopternix/goyui/widgetspec"

const (
	toWidget = "from the application to the widget"
	twoWay   = "two-way"
)

func describeBuiltin(spec *widgetspec.Spec) {
	property := func(name, kind, description, fallback string) {
		spec.Properties = append(spec.Properties, widgetspec.Property{
			Name: name, Type: kind, Description: description, Default: fallback,
		})
	}
	argument := func(name, kind, description string) {
		spec.Properties = append(spec.Properties, widgetspec.Property{
			Name: name, Type: kind, Description: description, Required: true,
		})
	}
	binding := func(name, kind, description, direction string) {
		spec.Properties = append(spec.Properties, widgetspec.Property{
			Name: name, Type: kind, Description: description, Binding: direction,
		})
	}
	handle := func(name, signature, description string) {
		spec.Events = append(spec.Events, widgetspec.Event{Name: name, Signature: signature, Description: description})
	}
	switch spec.ID {
	case "integerfield":
		argument("label", "string", "Label displayed above the field.")
		binding("value", "Value[int]", "Publish valid integer edits and observe external updates.", twoWay)
		argument("minimum", "int", "Inclusive minimum value.")
		argument("maximum", "int", "Inclusive maximum value.")
		handle("onChange", "func(int)", "Called after a valid edit changes the value.")
	case "gridview":
		binding("rows", "ReadonlySignal[[]string]", "Supply the text for each virtual cell.", toWidget)
		binding("selected", "Value[int]", "Share the selected index. Use -1 to clear selection.", twoWay)
		handle("onSelect", "func(int)", "Called with the index of the selected cell.")
	case "datatable":
		argument("columns", "[]TableColumn", "Describe the column IDs, headings, widths and sort options.")
		argument("cell", "func(int, string) string", "Return the text for a requested row and column.")
		binding("count", "ReadonlySignal[int]", "Supply the current row count.", toWidget)
		binding("selected", "Value[int]", "Share the selected row index.", twoWay)
		handle("onSelect", "func(int)", "Called with the selected row.")
		handle("onSort", "func(string, bool)", "Called with the column ID and ascending flag. The application supplies the reordered rows.")
	case "linechart":
		binding("points", "ReadonlySignal[[]float64]", "Supply the sampled series.", toWidget)
		argument("limit", "int", "Maximum sample count.")
		spec.Limitations = "The chart displays a single series on a fixed scale from 0 to 100."
	case "collapsible":
		argument("title", "string", "Visible section heading.")
		binding("expanded", "Value[bool]", "Share the section's open state.", twoWay)
		handle("onToggle", "func(bool)", "Called when the user expands or collapses the section.")
	case "popover":
		argument("label", "string", "Label for the anchor button.")
		argument("content", "Component", "Content of the overlay.")
		handle("onShow", "func()", "Called when the overlay opens.")
		handle("onHide", "func()", "Called when the overlay is dismissed.")
	case "stripe":
		argument("options", "[]RadioOption", "Supply the stable IDs and labels.")
		binding("selected", "Value[string]", "Share the active item ID.", twoWay)
		handle("onSelect", "func(string)", "Called with the activated item ID.")
	case "docking":
		argument("center", "Component", "Supply the center workspace.")
		argument("panel", "Component", "Supply the side panel.")
		argument("right", "bool", "Place tools on the right when true and on the left when false.")
	case "searchbox":
		binding("value", "Value[string]", "Share the current query.", twoWay)
		argument("delay", "time.Duration", "Coalesce edits over this duration.")
		handle("search", "func(string)", "Called with the latest query after the delay or on Enter.")
	case "settingspanel":
		argument("content", "Component", "Supply the settings fields.")
		handle("apply", "func()", "Called when the user applies changes.")
		handle("reset", "func()", "Called when the user resets the form.")
	case "wizard":
		argument("steps", "[]WizardStep", "Supply step titles, content and optional validation.")
		binding("current", "Value[int]", "Supply the initial step and observe navigation.", twoWay)
		handle("onStep", "func(int)", "Called after navigation to a different step.")
		handle("finish", "func()", "Called when the final step passes validation.")
		handle("cancel", "func()", "Called after the wizard returns to the first step.")
	case "markdownviewer":
		argument("markdown", "string", "Supply headings, prose, nested bullet lists and fenced code.")
		spec.Limitations = "Inline markup stays literal and external links are inert."
	case "repaintboundary":
		argument("content", "Component", "Supply the subtree to cache.")
		spec.Limitations = "Use drawing operations supported by the backend's retained scene recorder."
	case "gpuview":
		argument("width", "int", "Offscreen texture width in pixels.")
		argument("height", "int", "Offscreen texture height in pixels.")
		binding("position", "ReadonlySignal[float64]", "Set a horizontal position from 0 to 1.", toWidget)
		handle("onError", "func(error)", "Called once if rendering fails.")
		spec.Availability = "Requires a desktop renderer with an offscreen GPU texture provider."
	case "notification":
		property("severity", "NotificationSeverity", "Use NotificationWithSeverity for a blue, yellow or red accent.", "")
		argument("message", "string", "Message to display.")
		handle("dismiss", "func()", "Called when the user dismisses the message.")
	case "toast":
		argument("message", "string", "Message to display.")
		handle("dismiss", "func()", "Called when the user dismisses the message.")
	case "button":
		argument("text", "string", "Visible action label.")
		property("Primary", "style", "Use a filled button.", "")
		property("Destructive", "style", "Use the profile's error color for a destructive action.", "")
		property("Secondary", "style", "Use an outlined button.", "")
		property("TextOnly", "style", "Display an unfilled text action.", "")
		property("Tonal", "style", "Use a secondary filled appearance.", "")
		property("Small", "style", "Use the compact button size.", "")
		property("Disabled", "bool", "Disable mouse and keyboard activation.", "false")
		binding("EnabledWhen", "Value[bool]", "Enable activation when the value is true. EnabledWhenReadonly accepts a read-only signal.", "from the application to the widget")
		binding("BindText", "ReadonlySignal[string]", "Supply the visible action label.", toWidget)
		handle("OnClick", "func()", "Called on the UI thread after activation.")
		spec.Accessibility = "Uses the native focus order and the visible action label."
	case "textfield":
		argument("label", "string", "Visible and accessible field label.")
		binding("Bind", "Value[string]", "Share the current text.", "two-way")
		property("Placeholder", "string", "Hint shown for an empty field.", "")
		property("MaxLength", "int", "Maximum character count. Zero leaves the field unlimited.", "0")
		property("HideLabel", "style", "Keep the accessible label and hide its visual text.", "")
		property("Validate", "func(string) string", "Return an empty message to accept the current value.", "")
		handle("OnChange", "func(string)", "Called on the UI thread after a user edit.")
		handle("OnSubmit", "func(string)", "Called on the UI thread on Enter when validation passes.")
	case "textarea":
		argument("label", "string", "Visible and accessible field label.")
		binding("value", "Value[string]", "Share the current multiline text.", "two-way")
		property("ReadOnlyTextArea", "constructor", "Display a read-only signal with keyboard selection, copying, and scrolling.", "")
		spec.Accessibility = "Exposes a text-area role and supports Tab focus, keyboard selection, and clipboard shortcuts."
		spec.Limitations = "Long lines scroll horizontally. Edits normalize CRLF and CR to LF."
	case "checkbox":
		argument("label", "string", "Visible checkbox label.")
		binding("checked", "Value[bool]", "Share the checked state.", "two-way")
		property("config", "CheckboxOptions", "CheckboxWith supports disabled and indeterminate states, conditional enablement, and a change callback.", "")
		handle("OnChange", "func(bool)", "CheckboxWith reports the checked state after a user toggle.")
	case "dropdown":
		argument("placeholder", "string", "Prompt while no option is selected.")
		argument("items", "[]string", "Ordered option labels.")
		binding("selected", "Value[int]", "Share the zero-based selected index.", "two-way")
		handle("onChange", "func(int, string)", "DropdownWith reports the selected index and label after a user selection.")
	case "radio":
		argument("label", "string", "Accessible label for the radio group.")
		argument("options", "[]RadioOption", "Ordered labels and stable IDs.")
		binding("selected", "Value[string]", "Share the selected option ID.", twoWay)
		handle("onChange", "func(string)", "Called with the new option ID after a user selection.")
	case "slider":
		argument("hint", "string", "Accessible description of the value.")
		argument("minValue", "float32", "Lower bound of the range.")
		argument("maxValue", "float32", "Upper bound of the range.")
		argument("step", "float32", "Distance between selectable values.")
		binding("value", "Value[float32]", "Share the current slider value.", twoWay)
		handle("onChange", "func(float32)", "Called with the new value after a user change.")
	case "text", "statusbar":
		binding("text", "ReadonlySignal[string]", "Supply the text shown to the user.", "from the application to the widget")
	case "progressbar":
		binding("value", "ReadonlySignal[float64]", "Supply normalized progress in [0, 1].", "from the application to the widget")
	case "progress":
		argument("size", "int", "Indicator diameter in logical pixels.")
		binding("value", "ReadonlySignal[float64]", "Supply normalized progress in [0, 1].", toWidget)
		argument("indeterminate", "bool", "Display an activity spinner when true.")
	case "image":
		argument("src", "image.Image", "Raster to crop and scale.")
		argument("alt", "string", "Accessible alternative text.")
		argument("maxWidth", "int", "Maximum preferred width in logical pixels.")
		argument("maxHeight", "int", "Maximum preferred height in logical pixels.")
		argument("radius", "int", "Corner radius in logical pixels.")
	case "badge":
		binding("count", "ReadonlySignal[int]", "Supply the displayed count, visually capped at 99.", toWidget)
		argument("showZero", "bool", "Keep a zero count visible.")
	case "chip":
		argument("label", "string", "Visible chip label.")
		binding("selected", "Value[bool]", "Share the current selection.", twoWay)
		handle("onChange", "func(bool)", "Called after the user toggles the chip.")
	case "box":
		argument("style", "BoxStyle", "Set size, padding, alignment, surface and border.")
		spec.Children = "Accepts zero or more components in display order."
	case "expanded":
		spec.Children = "Accepts one child and fills remaining space among its siblings."
	case "flexbox":
		argument("gap", "int", "Space between items in logical pixels.")
		argument("wrap", "bool", "Wrap items across rows when space is limited.")
		argument("align", "Alignment", "Cross-axis alignment for each row.")
		spec.Children = "Each FlexItem contains a component and its relative grow factor."
	case "stack":
		argument("align", "Alignment", "Placement of the overlay children.")
		spec.Children = "Later children paint over earlier children."
	case "hbox", "vbox", "grid", "panel", "scrollview":
		if spec.ID == "grid" {
			argument("columns", "int", "Positive number of equal-width columns.")
		}
		padding := "0"
		if spec.ID == "panel" {
			padding = "12 at standard density"
		}
		property("Padding", "int", "Nonnegative space around the children in logical pixels.", padding)
		property("Gap", "int", "Nonnegative space between children in logical pixels.", "0")
		property("ID", "string", "Unique ID of this component in the window.", "")
		spec.Children = "Children accepts zero or more GoYUI components in display order."
	case "treeview":
		argument("label", "string", "Accessible tree label.")
		binding("root", "ReadonlySignal[TreeNode]", "Supply the hierarchy and stable node IDs.", toWidget)
		binding("selected", "Value[string]", "Share the selected node ID.", twoWay)
		handle("onSelect", "func(string)", "Called with the selected node ID.")
	case "splitview":
		argument("minLeft", "int", "Minimum left panel width in logical pixels.")
		argument("minRight", "int", "Minimum right panel width in logical pixels.")
		binding("ratio", "Value[float32]", "Share the left panel's fraction of available width.", twoWay)
		spec.Children = "Accepts a left and a right component in display order."
	case "tabview":
		argument("tabs", "[]Tab", "Ordered tab labels, content components and disabled states.")
		binding("selected", "Value[int]", "Share the zero-based index of the active tab.", twoWay)
		handle("onSelect", "func(int)", "Called after the user selects a tab.")
	case "toolbar":
		argument("height", "int", "Toolbar height in logical pixels.")
		argument("actions", "...ToolAction", "Ordered labels and mouse or keyboard actions.")
	case "menu":
		argument("menus", "...MenuItem", "Top-level labels containing commands or nested submenus.")
	case "dialog":
		argument("title", "string", "Title shown above the message.")
		argument("message", "string", "Optional informational text.")
		property("options", "DialogOptions", "Use the WithOptions methods to control backdrop and Escape dismissal.", "")
		spec.Limitations = "Alert presents an informational dialog with a Close action."
	case "listview":
		binding("rows", "ReadonlySignal[[]string]", "Supply the visible dataset as a snapshot.", toWidget)
		binding("selected", "Value[int]", "Share the zero-based index of the selected row.", twoWay)
		argument("rowHeight", "int", "Fixed height of each row in logical pixels.")
		handle("onSelect", "func(int)", "Called when the selected row changes.")
	case "filepicker", "directorypicker", "filedropzone":
		argument("app", "*App", "Application providing the native window.")
		argument("label", "string", "Picker action and dialog title.")
		binding("value", "Value[string]", "The selected path. Cancellation preserves the previous path.", "from the widget to the application")
		if spec.ID != "directorypicker" {
			property("extensions", "...string", "Allowed filename extensions, matched case-insensitively.", "any extension")
		}
		if spec.ID == "filedropzone" {
			property("enabled", "func() bool", "Predicate for accepting drops on the UI thread.", "always enabled")
			spec.Lifecycle = "Register before the application runs. Call the returned unregister function after it exits."
		} else {
			spec.Availability = "Native picker dialogs are enabled on Windows and macOS."
		}
	case "jobactions":
		argument("job", "*Job", "Job supplying readiness and cancellation state.")
		handle("start", "func(JobMode) error", "Called on the UI thread to capture input values and start the chosen mode.")
	case "jobprogress":
		argument("job", "*Job", "Job supplying progress and terminal result.")
	case "logviewer":
		argument("app", "*App", "Application dispatching updates and writing to the clipboard.")
		argument("file", "*os.File", "Caller-owned readable log file. New writes append to the file.")
		spec.Lifecycle = "The viewer reads on a worker and cancels updates on unmount. Keep the file open while mounted."
		spec.Limitations = "Copy all accepts files up to 4 MiB. Copy page is available for larger logs."
	}
	if spec.ID == "button" || spec.ID == "textfield" {
		property("ID", "string", "Unique ID of this component in the window.", "")
	}
	describeAppearance(spec)
}

func describeAppearance(spec *widgetspec.Spec) {
	var appearance string
	switch spec.ID {
	case "button":
		appearance = "Profile painter. Windows 11 uses a neutral default button and applies density to the standard size. Explicit Small keeps its own size."
	case "textfield", "integerfield", "searchbox":
		appearance = "Profile text-field painter. Windows 11 density controls the field height and inset. Editing and keyboard focus use GoGPU/UI."
	case "textarea":
		appearance = "GoYUI draws the focused border, selection, and caret from appearance tokens. Density controls inset. IME composition remains a backend gap."
	case "dropdown":
		appearance = "Profile painter. Windows 11 density controls the trigger height. GoGPU/UI supplies popup row geometry and interaction."
	case "checkbox", "radio", "slider", "chip", "badge", "tabview":
		appearance = "GoGPU/UI profile painter and widget geometry. The backend supplies interaction, keyboard handling where applicable, and accessibility."
	case "progress":
		appearance = "GoGPU/UI draws the circular indicator using the profile painter or semantic colors. Windows 11 shows a static arc when reduced motion is enabled."
	case "progressbar":
		appearance = "GoGPU/UI draws semantic progress and track colors. Windows 11 uses a thin track."
	case "scrollview":
		appearance = "GoGPU/UI scrollbar painter and scroll behavior. Track dimensions and drag hit targets use backend geometry."
	case "dialog":
		appearance = "Profile dialog painter. Overlay placement, default actions, Escape, and focus handling use GoGPU/UI."
	case "filepicker", "directorypicker", "filedropzone":
		appearance = "Composed GoYUI controls follow the window profile. The operating system draws supported native picker dialogs."
	case "panel":
		appearance = "GoYUI surface tokens and GoGPU/UI box layout. Explicit padding overrides the density default."
	case "box", "separator", "statusbar", "notification", "toast", "settingspanel", "wizard", "jobactions", "jobprogress", "toolbar", "logviewer":
		appearance = "Composed controls and semantic GoYUI surfaces follow the window appearance. Explicit sizes and gaps remain in logical pixels."
	case "hbox", "vbox", "grid", "flexbox", "stack", "expanded", "repaintboundary":
		appearance = "Layout or caching primitive. Child controls supply appearance and accessibility."
	case "text", "markdownviewer":
		appearance = "GoYUI typography and semantic text colors. GoGPU/UI supplies font shaping and fallback."
	case "image", "gpuview":
		appearance = "Application-supplied pixels or GPU drawing. Content dimensions and colors follow the caller or demo."
	case "gridview":
		appearance = "GoGPU/UI virtual layout with a Material painter in Material and a neutral semantic painter in other profiles. Cell sizes remain explicit."
	case "splitview":
		appearance = "Windows 11 uses a neutral GoGPU/UI painter. Other profiles use DevTools where available or the shared Material painter."
	case "menu":
		appearance = "Windows 11 uses GoGPU/UI's DevTools menu geometry with Windows profile colors. Menu input and placement use GoGPU/UI."
	case "linechart", "treeview", "listview", "datatable", "collapsible", "popover", "docking":
		appearance = "GoGPU/UI layout and interaction. DevTools uses its own painter. Other profiles fall back to shared Material geometry with profile colors."
	case "stripe":
		appearance = "Windows 11 uses a neutral text stripe with an active marker. DevTools and other profiles use their available GoGPU/UI painters. Geometry and input remain backend-owned."
	}
	if appearance != "" {
		if spec.Limitations != "" {
			spec.Limitations += " "
		}
		spec.Limitations += appearance
	}
}
