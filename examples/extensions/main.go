// Command extensions demonstrates explicit registration from a consumer package.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/goyui/examples/extensions/counter"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	describe := flag.String("describe", "", "write the Markdown reference for a widget ID")
	catalogJSON := flag.Bool("catalog", false, "write the native catalog as JSON")
	flag.Parse()
	if flag.NArg() != 0 || *describe != "" && *catalogJSON {
		return errors.New("use either -catalog or -describe <widget-ID>")
	}

	var registry yui.WidgetRegistry
	if err := yui.RegisterBuiltins(&registry); err != nil {
		return err
	}
	if err := counter.Register(&registry); err != nil {
		return err
	}
	catalog := registry.Freeze()
	if *describe != "" {
		spec, found := catalog.Lookup(*describe)
		if !found {
			return fmt.Errorf("unknown widget %q", *describe)
		}
		_, err := fmt.Print(spec.Markdown())
		return err
	}
	if *catalogJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(catalog.Specs())
	}
	count := yui.NewValue(0)
	return yui.Window("GoYUI widget extensions").Size(420, 220).Padding(16).Children(counter.Panel(count)).Run()
}
