package gapbuf

import (
	"strings"

	"github.com/LYH2263/go-gapbuf/internal/clone"
)

func (e *Engine) Has(id string) bool {
	_, err := e.Get(id)
	return err == nil
}

func (e *Engine) FindPrefix(prefix string) []*Record {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []*Record{}
	for _, id := range e.order {
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		r := e.items[id]
		out = append(out, &Record{
			ID:      r.ID,
			Payload: clone.Bytes(r.Payload),
			Meta:    clone.StringMap(r.Meta),
			At:      r.At,
		})
	}
	return out
}
