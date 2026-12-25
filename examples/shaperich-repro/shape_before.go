//go:build !fixed

package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const build = "BEFORE"

// Without Painter.ShapeRichTextWith, a drawing function that needs a
// TextShape has only the package's function: the shared text system, and
// none of the window's theme.
func shape(_ *ui.Painter, spans []ui.Span, st s.Attr, sh ui.TextShape) *ui.TextLayout {
	return ui.ShapeRichTextWith(spans, st, sh)
}
