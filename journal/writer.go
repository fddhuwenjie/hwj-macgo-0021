package journal

import (
	"context"
	"io"
	"sync"
)

type Writer struct {
	mu      sync.Mutex
	w       io.Writer
	version uint32
	seq     uint64
}

func NewWriter(w io.Writer, version uint32, startSeq uint64) *Writer {
	return &Writer{
		w:       w,
		version: version,
		seq:     startSeq,
	}
}

func (w *Writer) Append(ctx context.Context, payload []byte) (Record, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	rec := NewRecord(w.version, w.seq, payload)
	data, err := rec.Encode()
	if err != nil {
		return Record{}, err
	}

	// Advance the sequence number only after the write succeeds. A failed
	// write must leave the writer at its previous sequence so the next append
	// reuses the same number instead of leaving a gap in the journal.
	if _, err := w.w.Write(data); err != nil {
		return Record{}, err
	}
	w.seq++
	return rec, nil
}

func (w *Writer) NextSeq() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.seq
}
