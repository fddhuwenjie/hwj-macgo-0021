package audit

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

func ExportJSONL(ctx context.Context, events []Event, w io.Writer) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	enc := json.NewEncoder(w)
	for _, e := range events {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := enc.Encode(e); err != nil {
			return err
		}
	}

	return nil
}

func VerifyExport(ctx context.Context, r io.Reader) ([]Event, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var events []Event
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)

	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var e Event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	if err := sc.Err(); err != nil {
		return nil, err
	}

	prev := ""
	for i, e := range events {
		if e.PrevHash != prev {
			return nil, fmt.Errorf("audit: chain broken at event %d", i)
		}
		if e.Hash != e.ComputeHash() {
			return nil, fmt.Errorf("audit: hash mismatch at event %d", i)
		}
		prev = e.Hash
	}

	return events, nil
}
