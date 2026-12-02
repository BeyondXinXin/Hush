package lsp

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/fsutil"
)

// DocumentSymbol uses byte offsets in the same document snapshot as the response.
type DocumentSymbol struct {
	Name      string
	Kind      int
	Range     Range
	Selection Range
	Children  []DocumentSymbol
}

func (m *Manager) DocumentSymbols(ctx context.Context, path string) ([]DocumentSymbol, error) {
	raw, text, enc, err := m.query(ctx, path, 0, "textDocument/documentSymbol")
	if err != nil {
		return nil, err
	}
	return decodeSymbols(raw, text, enc, path)
}

type wireSymbol struct {
	Name           string
	Kind           int
	Range          *protocolRange
	SelectionRange *protocolRange
	Location       *struct {
		URI   string
		Range protocolRange
	}
	Children []wireSymbol
}

func decodeSymbols(raw json.RawMessage, text string, enc PosEncoding, path string) ([]DocumentSymbol, error) {
	var items []wireSymbol
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}

	// Build the line index once. Resolving each symbol from the beginning
	// of a large file would repeatedly scan the same lines.
	starts := []int{0}
	for start := 0; start < len(text); {
		i := strings.IndexAny(text[start:], "\r\n")
		if i < 0 {
			break
		}
		start = lineBreakEnd(text, start+i)
		starts = append(starts, start)
	}
	offset := func(p Position) int {
		if p.Line >= len(starts) {
			return len(text)
		}
		start := starts[max(p.Line, 0)]
		return start + PositionToOffset(text[start:], Position{Character: p.Character}, enc)
	}
	span := func(r protocolRange) Range {
		start := offset(r.Start)
		return Range{Start: start, End: max(start, offset(r.End))}
	}
	var decode func([]wireSymbol) []DocumentSymbol
	decode = func(items []wireSymbol) []DocumentSymbol {
		var out []DocumentSymbol
		for _, item := range items {
			r := item.Range
			if loc := item.Location; loc != nil {
				file, err := uriPath(loc.URI)
				if err != nil || !fsutil.EqualPath(file, path) {
					continue
				}
				r = &loc.Range
			}
			if r == nil || item.Name == "" {
				continue
			}
			extent := span(*r)
			selection := extent
			if item.SelectionRange != nil {
				selection = span(*item.SelectionRange)
			}
			out = append(out, DocumentSymbol{Name: item.Name, Kind: item.Kind, Range: extent, Selection: selection, Children: decode(item.Children)})
		}
		return out
	}
	return decode(items), nil
}
