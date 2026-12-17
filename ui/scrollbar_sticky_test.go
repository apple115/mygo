package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A horizontal scroll bar of a container taller than the clip that holds
// it sits at the bottom of what shows of it, not at the bottom of its own
// box, which the clip cuts off; its track still maps the whole box.
func TestHorizontalScrollbarPinsToVisibleBottom(t *testing.T) {
	var outer, inner Element
	tt := NewTester(func() {
		outer = Box().Label("viewport").Style(style.Width(200), style.Height(120), style.Overflow(style.Scroll)).Children(func() {
			inner = Box().Label("wide").Style(style.Width(200), style.Height(400), style.NoShrink(true), style.Overflow(style.ScrollX)).
				ScrollbarStyle(ScrollbarStyle{TrackWidth: 12, ThumbWidth: 6, Track: barRed, Thumb: barRed}).Children(func() {
				Box().Style(style.Width(600), style.Height(400), style.NoShrink(true))
			})
			Box().Style(style.Width(200), style.Height(300), style.NoShrink(true))
		})
	}, 240, 160)
	id := inner.node()
	tt.MoveTo(Point{100, 50})
	g := tt.e.barGeometry(id, tt.e.absRect(id))
	if !g.horizontal || g.hTrack.W != 200 {
		t.Fatalf("horizontal track = %+v, want the full 200 DIP box", g.hTrack)
	}
	// The box runs to y=400, clipped at the outer viewport's bottom y=120:
	// the bar's 12 DIP track ends there.
	if g.hTrack.Y != 108 || g.hTrack.H != 12 {
		t.Fatalf("horizontal track at y=%v h=%v, want y=108 h=12 at the visible bottom", g.hTrack.Y, g.hTrack.H)
	}
	if !overBar(tt, id, Point{150, 114}) {
		t.Fatal("the pinned horizontal bar does not take presses at the visible bottom")
	}
	img := tt.Image()
	if got := img.RGBAAt(int(150*float32(img.Bounds().Dx())/240), int(114*float32(img.Bounds().Dy())/160)); got != asRGBA(barRed) {
		t.Errorf("track pixel at the visible bottom = %v, want %v", got, asRGBA(barRed))
	}

	// The drag still maps the full track: halfway along x scrolls halfway.
	tt.Press(Point{g.h.X + g.h.W/2, g.h.Y + g.h.H/2}, 0)
	if tt.e.barDrag.id != id {
		t.Fatal("pressing the pinned thumb did not start a drag")
	}
	tt.MoveTo(Point{g.h.X + g.h.W/2 + (g.hTrack.W-4-g.h.W)/2, g.h.Y + g.h.H/2})
	xe := tt.e.ext[id]
	if xe.scrollX <= 0 || xe.scrollX >= xe.contentW-xe.contentW/2 {
		t.Errorf("dragging the pinned thumb halfway scrolled x to %v", xe.scrollX)
	}
	tt.Release(Point{g.h.X + g.h.W/2 + (g.hTrack.W-4-g.h.W)/2, g.h.Y + g.h.H/2})

	// Scrolled partway off the top, the bar follows the clip's bottom.
	tt.MoveTo(Point{100, 50})
	outer.ScrollTo(0, 300)
	tt.Frame()
	g = tt.e.barGeometry(id, tt.e.absRect(id))
	if g.hTrack.Y != 88 {
		t.Fatalf("partly visible horizontal track at y=%v, want 88", g.hTrack.Y)
	}
	// Scrolled wholly out of view, it has no bar and takes no presses.
	outer.ScrollTo(0, 500)
	tt.Frame()
	tt.MoveTo(Point{100, 50})
	g = tt.e.barGeometry(id, tt.e.absRect(id))
	if g.horizontal || g.vertical {
		t.Fatalf("the bar of a container out of view still shows: %+v", g)
	}
	if overBar(tt, id, Point{150, 114}) {
		t.Fatal("the bar of a container out of view takes presses")
	}
}
