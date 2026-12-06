package showcase

import (
	"context"
	"fmt"
)

// Run opens Studio and blocks on the calling thread until its native window
// closes. Call it from main. The context scopes the demos' background work.
func Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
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
