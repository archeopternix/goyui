package widgetspec

import (
	"fmt"
	"strings"
)

// Markdown renders a native reference using the same sections for every widget.
func (s Spec) Markdown() string {
	var out strings.Builder
	section := func(title, body string) {
		if body != "" {
			fmt.Fprintf(&out, "## %s\n\n%s\n\n", title, body)
		}
	}
	fmt.Fprintf(&out, "# %s\n\n", s.Name)
	section("Overview", s.Summary)
	section("Availability and requirements", s.Availability)
	section("Installation and registration", fmt.Sprintf("Import `%s`. Its registry ID is `%s`.", s.Package, s.ID))
	section("Fluent API", "```go\n"+s.Example+"\n```")
	if len(s.Properties) > 0 {
		out.WriteString("## Properties\n\n")
		for _, prop := range s.Properties {
			fmt.Fprintf(&out, "- `%s` (`%s`). %s", prop.Name, prop.Type, prop.Description)
			if prop.Required {
				out.WriteString(" Required.")
			}
			if prop.Default != "" {
				fmt.Fprintf(&out, " Default `%s`.", prop.Default)
			}
			if prop.Binding != "" {
				fmt.Fprintf(&out, " Binding direction is %s.", prop.Binding)
			}
			out.WriteByte('\n')
		}
		out.WriteByte('\n')
	}
	if len(s.Events) > 0 {
		out.WriteString("## Events\n\n")
		for _, event := range s.Events {
			fmt.Fprintf(&out, "- `%s` (`%s`). %s\n", event.Name, event.Signature, event.Description)
		}
		out.WriteByte('\n')
	}
	section("Children and layout", s.Children)
	section("Document formats", "Available through the native Go API.")
	section("Lifecycle and threading", s.Lifecycle)
	section("Accessibility", s.Accessibility)
	section("Limitations and migration", s.Limitations)
	fmt.Fprintf(&out, "## Package and provenance\n\n- Package `%s`\n- Constructor `%s`\n- Descriptor contract version %d\n",
		s.Package, s.Constructor, s.ContractVersion)
	if s.Version != "" {
		fmt.Fprintf(&out, "- Widget version `%s`\n", s.Version)
	}
	if s.License != "" {
		fmt.Fprintf(&out, "- License `%s`\n", s.License)
	}
	if s.SourceURL != "" {
		fmt.Fprintf(&out, "- [Source](%s)\n", s.SourceURL)
	}
	return out.String()
}
