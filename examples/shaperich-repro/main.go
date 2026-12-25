// Shaperich-repro reproduces https://github.com/egoist/mygo/issues/4382:
// rich text shaped with a TextShape in a Draw ignores the window's theme
// and waits on the text system the windows share.
//
//	go run ./examples/shaperich-repro                    # before
//	go test -bench . -cpu 1,8 ./examples/shaperich-repro
//
// With the fix, whose branch is fix/shape-rich-text-with of the same fork:
//
//	git checkout bc5774ae5 -- ui
//	go run -tags fixed ./examples/shaperich-repro        # after
//	go test -tags fixed -bench . -cpu 1,8 ./examples/shaperich-repro
//	git checkout HEAD -- ui                              # undo
package main

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	themeSize = 24
	workers   = 8
	frames    = 150
)

var (
	label = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	value = s.Of(s.FontSize(16), s.FontWeight(700))
	frame = s.Of(s.Width(s.Fill), s.Height(100), s.Background(s.Palette.Surface))
)

// waits are the times a goroutine waited for a text system's lock, and
// those of them in Painter.RichText.
type waits struct{ total, richText int64 }

// lockWaits reads the waits so far from Go's mutex profile.
func lockWaits() (w waits) {
	recs := make([]runtime.BlockProfileRecord, 4096)
	n, ok := runtime.MutexProfile(recs)
	for !ok {
		recs = make([]runtime.BlockProfileRecord, 2*n)
		n, ok = runtime.MutexProfile(recs)
	}
	for _, r := range recs[:n] {
		// The mutex is one that a method of text.System unlocks: the
		// profile also has the locks of Go's runtime, as its collector's.
		mutex, inText, inRichText := false, false, false
		stack := runtime.CallersFrames(r.Stack())
		for first := true; ; {
			f, more := stack.Next()
			if strings.HasPrefix(f.Function, "sync.") || strings.HasPrefix(f.Function, "internal/sync.") {
				mutex = true
			} else if first {
				inText = mutex && strings.Contains(f.Function, "internal/text.(*System)")
				first = false
			}
			inRichText = inRichText || strings.HasSuffix(f.Function, "ui.(*Painter).RichText")
			if !more {
				break
			}
		}
		if inText {
			w.total += r.Count
			if inRichText {
				w.richText += r.Count
			}
		}
	}
	return w
}

// measure draws in RenderDraw on several goroutines at once, each text
// new so that no cache answers for it, and returns the waits it took.
func measure() waits {
	before := lockWaits()
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for i := range frames {
				ui.RenderDraw(300, 100, 1, func(p *ui.Painter, r ui.Rect) {
					spans := []ui.Span{{Text: fmt.Sprintf("worker %d shapes frame %d", w, i)}}
					p.TextSpans(shape(p, spans, s.Attr{}, ui.TextShape{Width: r.W, Align: s.Center}), spans, 0, 0, s.Palette.Text)
					p.RichText(0, 50, r.W, ui.Span{Text: fmt.Sprintf("worker %d paints frame %d", w, i)})
				})
			}
		})
	}
	wg.Wait()
	after := lockWaits()
	return waits{after.total - before.total, after.richText - before.richText}
}

func view() {
	c := ui.Current()
	theme := ui.LightTheme()
	theme.FontSize = themeSize
	c.SetTheme(theme)

	result := ui.NewSignal(waits{-1, -1})
	go func() {
		// Once the window has drawn: it shares the lock measured.
		time.Sleep(time.Second)
		w := measure()
		fmt.Printf("%s: waits for the text lock: %d, through p.RichText: %d\n", build, w.total, w.richText)
		c.Post(func() { result.Set(w) })
	}()
	count := func(get func(waits) int64) func() string {
		return func() string {
			if n := get(result.Get()); n >= 0 {
				return fmt.Sprint(n)
			}
			return "measuring…"
		}
	}

	fixed := []ui.Span{{Text: "First line\nSecond line"}}
	fixedLayout := ui.ShapeRichTextWith(fixed, s.Of(s.FontSize(16), s.FixedLineHeight(40)), ui.TextShape{})
	fmt.Printf("%s: FixedLineHeight(40), 2 lines: %.1f high\n", build, fixedLayout.Height)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8), s.Background(s.Palette.Background)).Children(func() {
		ui.Text(build).Style(s.FontSize(20), s.FontWeight(700))

		ui.Text(fmt.Sprintf("1. Expected: a RichText element, in the theme's FontSize (%d)", themeSize)).Style(label)
		ui.Box().Style(frame).Children(func() {
			ui.RichText(func() { ui.Text("Rich text in the theme's size") })
		})

		ui.Text("2. The same text, shaped with a TextShape in a Draw: should look as 1").Style(label)
		ui.Box().Style(frame).Draw(func(p *ui.Painter, r ui.Rect) {
			spans := []ui.Span{{Text: "Rich text in the theme's size"}}
			p.TextSpans(shape(p, spans, s.Attr{}, ui.TextShape{Width: r.W}), spans, r.X, r.Y, s.Palette.Text)
		})

		ui.Text(fmt.Sprintf("3. ui.ShapeRichTextWith, FixedLineHeight(40), 2 lines: should be 80 high, is %.1f (blue)", fixedLayout.Height)).Style(label)
		ui.Box().Style(frame).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fixedLayout.Height}, s.Hex("#bfdbfe"), 0)
			p.TextSpans(fixedLayout, fixed, r.X, r.Y, s.Palette.Text)
		})

		ui.Text(fmt.Sprintf("4. Waits for the text systems' locks, %d workers in RenderDraw: should be 0", workers)).Style(label)
		ui.Text(count(func(w waits) int64 { return w.total })).Style(value)
		ui.Text("    of them through p.RichText").Style(label)
		ui.Text(count(func(w waits) int64 { return w.richText })).Style(value)
	})
}

func main() {
	runtime.SetMutexProfileFraction(1)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Rich text repro: " + build,
			Width:   620,
			Height:  640,
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
