// Command showcase runs the native GoYUI Studio.
package main

import (
	"context"
	"log"

	"github.com/archeopternix/goyui/showcase"
)

func main() {
	if err := showcase.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
