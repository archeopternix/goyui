// Package widgetspec describes native widget APIs for catalog consumers.
package widgetspec

// ContractVersion is the supported descriptor contract major version.
const ContractVersion = 1

// Property describes a constructor argument or builder option.
type Property struct {
	Name        string
	Type        string
	Description string
	Default     string
	Binding     string
	Required    bool
}

// Event describes a typed Go callback.
type Event struct {
	Name        string
	Signature   string
	Description string
}

// Spec describes a widget made available by a compiled Go package.
type Spec struct {
	ID              string
	Name            string
	Category        string
	Summary         string
	Package         string
	Constructor     string
	Example         string
	Limitations     string
	ContractVersion int
	Version         string
	License         string
	SourceURL       string
	Availability    string
	Children        string
	Lifecycle       string
	Accessibility   string
	Properties      []Property
	Events          []Event
}
