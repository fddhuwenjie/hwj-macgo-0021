package application

import (
	"context"
	"fmt"
)

type Step struct {
	Name string
	Run  func(ctx context.Context) error
	Undo func(ctx context.Context) error
}

func RunSteps(ctx context.Context, steps []Step) error {
	if ctx == nil {
		ctx = context.Background()
	}
	completed := 0
	for _, step := range steps {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if step.Run == nil {
			return fmt.Errorf("application: step %q has nil run", step.Name)
		}
		err := step.Run(ctx)
		if err != nil {
			// Compensate in reverse order: later steps mutate state that
			// earlier steps' Undo relies on, so the most recent change must be
			// reverted before its predecessors can restore consistent state.
			for i := completed - 1; i >= 0; i-- {
				if steps[i].Undo != nil {
					if undoErr := steps[i].Undo(ctx); undoErr != nil {
						return fmt.Errorf("application: run step %q: %w; undo step %q: %v", step.Name, err, steps[i].Name, undoErr)
					}
				}
			}
			return fmt.Errorf("application: step %q: %w", step.Name, err)
		}
		completed++
	}
	return nil
}
