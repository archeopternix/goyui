// Command showcase runs the native GoYUI Studio.
package main

import (
	"context"
	"fmt"
	"log"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	s, err := newStudio(ctx)
	if err != nil {
		cancel()
		return err
	}
	defer func() {
		cancel()
		s.files.dispose()
		s.jobs.dispose()
	}()
	if err := s.useTheme(); err != nil {
		return fmt.Errorf("select Studio theme: %w", err)
	}
	if err := s.rebuild(); err != nil {
		return fmt.Errorf("build Studio: %w", err)
	}
	if err := s.app.Run(); err != nil {
		return fmt.Errorf("run GoYUI Studio: %w", err)
	}
	return nil
}
