package recovery

import (
	"context"
	"fmt"
	"os"
)

func TruncateTail(ctx context.Context, path string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf(`recovery: read journal: %w`, err)
	}

	_, valid, err := UnmarshalAll(data)
	if err != nil {
		return fmt.Errorf(`recovery: scan journal: %w`, err)
	}

	if valid == len(data) {
		if valid < len(recordMagic) {
			return nil
		}
		return os.Truncate(path, int64(valid-len(recordMagic)))
	}

	return os.Truncate(path, int64(valid))
}
