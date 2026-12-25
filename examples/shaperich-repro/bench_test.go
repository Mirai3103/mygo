package main

import (
	"fmt"
	"sync/atomic"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// n makes texts no cache has.
var n atomic.Int64

// run draws frames of eight lines in RenderDraw: of new text each time when
// fresh, else of the same.
func run(b *testing.B, fresh bool, draw func(p *ui.Painter, r ui.Rect, sp []ui.Span)) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ui.RenderDraw(300, 200, 1, func(p *ui.Painter, r ui.Rect) {
				for i := range 8 {
					t := fmt.Sprintf("line %d of a scoreboard, drawn often", i)
					if fresh {
						t = fmt.Sprintf("line %d of a scoreboard, drawn once", n.Add(1))
					}
					draw(p, r, []ui.Span{{Text: t}})
				}
			})
		}
	})
}

func rich(p *ui.Painter, r ui.Rect, sp []ui.Span) { p.RichText(0, 0, r.W, sp...) }
func with(p *ui.Painter, r ui.Rect, sp []ui.Span) {
	p.TextSpans(shape(p, sp, s.FontSize(14), ui.TextShape{Width: r.W}), sp, 0, 0, s.Palette.Text)
}

func BenchmarkRichTextNew(b *testing.B)  { run(b, true, rich) }
func BenchmarkRichTextSame(b *testing.B) { run(b, false, rich) }
func BenchmarkWithNew(b *testing.B)      { run(b, true, with) }
func BenchmarkWithSame(b *testing.B)     { run(b, false, with) }
