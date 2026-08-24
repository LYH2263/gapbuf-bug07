package gapbuf_test

import (
	"context"
	"testing"
)

func TestBug07_QueryResultIsolate(t *testing.T) {
	e := newEngine(t)
	if err := e.Put(context.Background(), "pre/1", []byte("a"), map[string]string{"t": "1"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Put(context.Background(), "pre/2", []byte("b"), map[string]string{"t": "2"}); err != nil {
		t.Fatal(err)
	}
	found := e.FindPrefix("pre/")
	if len(found) < 2 {
		t.Fatal("short")
	}
	found[0].Meta["t"] = "mut"
	r, err := e.Get("pre/1")
	if err != nil {
		t.Fatal(err)
	}
	if r.Meta["t"] == "mut" {
		t.Fatal("meta alias")
	}
}
