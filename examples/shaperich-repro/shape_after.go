//go:build fixed

package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const build = "AFTER"

func shape(p *ui.Painter, spans []ui.Span, st s.Attr, sh ui.TextShape) *ui.TextLayout {
	return p.ShapeRichTextWith(spans, st, sh)
}
