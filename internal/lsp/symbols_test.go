package lsp

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func TestDocumentSymbolsUseSynchronizedUTF16Ranges(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "main.go")
	m, transcript := fakeManager(t, root, fakeConfig{Symbols: json.RawMessage(`[{
		"name":"outer","kind":12,
		"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}},
		"selectionRange":{"start":{"line":1,"character":2},"end":{"line":1,"character":3}},
		"children":[{"name":"inner","kind":13,"range":{"start":{"line":1,"character":3},"end":{"line":1,"character":4}}}]
	}]`)})
	m.Open(path, "go", 1, "//\r\n😀xy\r\n")
	if !managerReady(t, m).DocumentSymbols {
		t.Fatal("symbol support was not recorded at initialization")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	items, err := m.DocumentSymbols(ctx, path)
	if err != nil || len(items) != 1 || len(items[0].Children) != 1 {
		t.Fatalf("document symbols %v, error %v", items, err)
	}
	if sym := items[0]; sym.Range != (Range{4, 10}) || sym.Selection != (Range{8, 9}) || sym.Children[0].Selection != (Range{9, 10}) {
		t.Fatalf("incorrect symbol offsets: %+v", sym)
	}
	reqs := matchingEvents(t, transcript, "textDocument/documentSymbol")
	if len(reqs) != 1 {
		t.Fatalf("got %d symbol requests", len(reqs))
	}
	params := decodeParams[map[string]json.RawMessage](t, reqs[0])
	if len(params) != 1 || params["textDocument"] == nil {
		t.Fatalf("unexpected documentSymbol parameters: %s", reqs[0].Params)
	}
}
