package widgetinventory

import (
	"strings"

	"github.com/archeopternix/goyui/widgetspec"
)

// Business returns the descriptors for business widgets.
func Business() []widgetspec.Spec {
	return inventory("Business", []inventoryWidget{
		{"form", "Form", "Validate fields and submit or reset host-owned values.", "business.Form(fields, submit, reset)", "submit func() error;reset func()", ""},
		{"formfield", "Form field", "Display an input with a label and validation message.", "business.FormField(field, problem)", "", ""},
		{"validationsummary", "Validation summary", "Select a validation issue to focus its field.", "business.ValidationSummary(issues, focus)", "select func(string)", ""},
		{"decimalfield", "Decimal field", "Edit an exact base-ten amount.", "business.DecimalField(label, amount, '.', changed)", "change func(Decimal)", "Specify a dot or comma decimal separator."},
		{"currencyfield", "Currency field", "Bind an exact amount and a separate currency code.", "business.CurrencyField(label, amount, currency, codes, '.', changed)", "change func(Decimal, string)", "The host supplies currency codes."},
		{"percentagefield", "Percentage field", "Edit exact percentage points.", "business.PercentageField(label, percent, '.', changed)", "change func(Decimal)", "A value of 25 means 25 percent."},
		{"passwordfield", "Password field", "Mask an editable secret.", "business.PasswordField(label, secret, changed)", "change func(string)", "The host owns storage and must keep secret values out of logs."},
		{"emailfield", "Email field", "Validate the syntax of a mailbox address.", "business.EmailField(label, email, changed)", "change func(string)", "Validation covers syntax."},
		{"datefield", "Date field", "Edit an ISO calendar date with text or a calendar.", "business.DateField(label, date, changed)", "change func(Date)", "An empty date represents an unset value."},
		{"daterangefield", "Date range field", "Edit ordered date-only bounds.", "business.DateRangeField(label, dates, changed)", "change func(DateRange)", "An empty start or end represents an open bound."},
		{"multiselect", "Multi-select", "Select multiple choices by their stable IDs.", "business.MultiSelect(label, choices, selected, changed)", "change func([]string)", ""},
		{"autocomplete", "Auto-complete", "Search asynchronously and select a stable result.", "business.AutoComplete(app, ctx, label, query, selected, search, picked)", "search ChoiceSearch;select func(RadioOption)", "The host supplies and cancels searches."},
		{"lookupfield", "Lookup field", "Search by label and select or clear a host result.", "business.LookupField(app, ctx, label, query, selected, search, picked)", "search ChoiceSearch;select func(RadioOption)", "Clearing reports an empty option."},
		{"editabledatatable", "Editable data table", "Edit and validate a typed cell in a virtual table.", "business.EditableDataTable(label, columns, rows, rowID, selected, commit, sortRows)", "commit func(string, T) error;sort func(string, bool)", "The host commits row updates."},
		{"filterbar", "Filter bar", "Apply or reset typed filter criteria.", "business.FilterBar(controls, criteria, defaults, changed)", "change func(T)", ""},
		{"masterdetail", "Master detail", "Select a stable master item and show its details.", "business.MasterDetail(items, selected, detail, picked)", "select func(string)", ""},
		{"pagination", "Pagination", "Navigate a bounded one-based page range.", "business.Pagination(page, count, changed)", "change func(int)", ""},
		{"addressform", "Address form", "Edit postal fields and validate host-specific rules.", "business.AddressForm(label, address, countries, validate, changed, submit)", "change func(Address);submit func(Address) error", "The host supplies available countries and local validation."},
		{"kanbanboard", "Kanban board", "Request card moves by dragging or using keyboard controls.", "business.KanbanBoard(columns, cards, move)", "move func(string, string) error", "The host approves moves and publishes updated cards."},
	})
}

// Media returns the descriptors for media widgets.
func Media() []widgetspec.Spec {
	return inventory("Media", []inventoryWidget{
		{"imageviewer", "Image viewer", "Fit, zoom and pan a raster image.", "media.ImageViewer(source, label, view, changed)", "change func(ImageView)", "Use DecodeImage for bounded JPEG, PNG or GIF decoding."},
		{"thumbnail", "Thumbnail", "Show a bounded preview and optional activation.", "media.Thumbnail(image, label, 120, open)", "activate func()", ""},
		{"imagegallery", "Image gallery", "Browse a virtual thumbnail grid by stable ID.", "media.ImageGallery(label, images, selected, picked, open)", "select func(string);activate func(string)", "Supply thumbnails and load originals on demand."},
		{"imagecomparison", "Image comparison", "Compare two images at a movable split.", "media.ImageComparison(before, after, label, split, changed)", "change func(float32)", "The split ranges from zero to one."},
		{"histogram", "Histogram", "Display sampled image luminance bins.", "media.Histogram(label, bins)", "", "Use ImageHistogram to compute bins from a bounded sample."},
		{"timeline", "Timeline", "Seek and select a duration range.", "media.Timeline(duration, position, selected, seek, selectRange)", "seek func(time.Duration);select func(TimeRange)", "Offsets are relative to the start of the media."},
		{"videoplayer", "Video player", "Control a video transport and present decoded frames.", "media.VideoPlayer(app, ctx, label, transport)", "", "Requires a host-supplied MediaTransport for decoding, frame delivery and playback."},
		{"audioplayer", "Audio player", "Control an audio playback transport.", "media.AudioPlayer(app, ctx, label, transport)", "", "Requires a host-supplied MediaTransport for decoding and audio output."},
		{"audiowaveform", "Audio waveform", "Display downsampled peaks with seek and range selection.", "media.AudioWaveform(label, peaks, duration, position, selected, seek, selectRange)", "seek func(time.Duration);select func(TimeRange)", "ReadWaveform accepts signed 16-bit little-endian mono PCM."},
		{"cropeditor", "Crop editor", "Preview and apply a crop in source coordinates.", "media.CropEditor(image, label, selection, changed, apply, cancel)", "change func(image.Rectangle);apply func(image.Rectangle) error;cancel func()", ""},
		{"coloradjustment", "Color adjustment", "Preview and apply non-destructive image adjustments.", "media.ColorAdjustment(image, label, settings, changed, apply)", "change func(ColorSettings);apply func(ColorSettings) error", "Use AdjustImage to render the full-size result."},
	})
}

type inventoryWidget struct{ id, name, summary, example, events, limitations string }

func inventory(category string, entries []inventoryWidget) []widgetspec.Spec {
	specs := make([]widgetspec.Spec, 0, len(entries))
	for _, entry := range entries {
		pkg := strings.ToLower(category)
		constructor, _, _ := strings.Cut(strings.TrimPrefix(entry.example, pkg+"."), "(")
		spec := widgetspec.Spec{
			ID: entry.id, Name: entry.name, Category: category, Summary: entry.summary,
			Package: "github.com/archeopternix/goyui/" + pkg, Constructor: constructor, Example: entry.example,
			License: "MIT", SourceURL: "https://github.com/archeopternix/goyui",
			Lifecycle: "Create and update widgets on the UI thread. Widget subscriptions are released on unmount.",
		}
		spec.Limitations = entry.limitations
		if spec.Limitations != "" {
			spec.Limitations += " "
		}
		switch entry.id {
		case "histogram", "audiowaveform":
			spec.Limitations += "The raster plot uses semantic surface and accent colors. Shared controls use the active profile."
		case "imageviewer", "thumbnail", "imagegallery", "imagecomparison", "cropeditor", "coloradjustment", "videoplayer":
			spec.Limitations += "Shared controls follow the appearance. Raster content and editing geometry follow the source media."
		default:
			spec.Limitations += "Composes shared GoYUI controls. Appearance, keyboard behavior, and geometry follow the underlying controls."
		}
		if entry.id == "audioplayer" || entry.id == "videoplayer" {
			spec.Availability = "Available with a host-supplied MediaTransport."
		}
		for item := range strings.SplitSeq(entry.events, ";") {
			name, signature, ok := strings.Cut(item, " ")
			if ok {
				callback := "on" + strings.ToUpper(name[:1]) + name[1:]
				spec.Events = append(spec.Events, widgetspec.Event{Name: callback, Signature: signature, Description: inventoryEventDescription(name)})
			}
		}
		specs = append(specs, spec)
	}
	return specs
}

func inventoryEventDescription(name string) string {
	switch name {
	case "activate":
		return "Called when the user opens the selected item."
	case "apply":
		return "Receives the validated settings when the user applies them."
	case "cancel":
		return "Called when the user discards the current edit."
	case "commit":
		return "Receives the row ID and proposed typed update."
	case "move":
		return "Receives the card ID and proposed destination."
	case "reset":
		return "Called when the user resets the form."
	case "search":
		return "Runs a cancellable host lookup on a worker."
	case "seek":
		return "Receives the requested time offset."
	case "select":
		return "Receives the selected value or stable ID."
	case "sort":
		return "Receives the column ID and ascending flag."
	case "submit":
		return "Called after validation succeeds."
	default:
		return "Receives the updated value."
	}
}
