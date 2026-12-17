package ui

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
)

// Near its bar a scroll container thickens the thumb to HoverWidth and
// shows its track; dragging keeps that width and darkens it to Active.
// Away from the bars it stays thin with no track.
func TestScrollbarNearEdgePeek(t *testing.T) {
	track, thumb, hover, active := style.RGB(10, 20, 30), style.RGB(200, 10, 20), style.RGB(30, 200, 40), style.RGB(40, 50, 220)
	tt, _ := scrollerTester(ScrollbarStyle{
		TrackWidth: 16, ThumbWidth: 4, HoverWidth: 10, HoverZone: 14,
		MinLength: 24, Track: track, Thumb: thumb, Hover: hover, Active: active,
	}, nil)
	at := func(x, y float32) color.RGBA { return pixelAt(tt.Image(), 140, x, y) }
	white := color.RGBA{255, 255, 255, 255}
	tt.MoveTo(Point{50, 50})
	// At rest the 4 DIP thumb sits at x 90..94, in Thumb, and no track is drawn.
	if got := at(92, 20); got != asRGBA(thumb) {
		t.Fatalf("rest thumb = %v, want %v", got, thumb)
	}
	if got := at(86, 70); got != white {
		t.Fatalf("rest track at (86, 70) = %v, want no track", got)
	}
	// Near the right edge (x >= 70), the thumb widens to 10 DIP (x 87..97)
	// and the track shows; the horizontal bar is not near and draws none.
	tt.MoveTo(Point{76, 50})
	if got := at(88, 20); got != asRGBA(hover) {
		t.Errorf("near-edge thumb at (88, 20) = %v, want %v", got, hover)
	}
	if got := at(86, 70); got != asRGBA(track) {
		t.Errorf("near-edge track at (86, 70) = %v, want %v", got, track)
	}
	if got := at(50, 86); got != white {
		t.Errorf("far horizontal track at (50, 86) = %v, want none", got)
	}
	// Dragging keeps the hover width and takes Active.
	tt.Press(Point{92, 20}, 0)
	tt.Frame()
	if got := at(88, 20); got != asRGBA(active) {
		t.Errorf("dragged thumb at (88, 20) = %v, want %v", got, active)
	}
	tt.Release(Point{92, 20})
	// Moving back into the content returns to the thin rest bar without a track.
	tt.MoveTo(Point{50, 50})
	if got := at(92, 20); got != asRGBA(thumb) {
		t.Errorf("rest thumb after leave = %v, want %v", got, thumb)
	}
	if got := at(86, 70); got != white {
		t.Errorf("track after leaving edge = %v, want none", got)
	}
}

// Marks paint as ticks on the bar, report hover with an anchor and index,
// activate on a press outside the thumb, and leave the thumb's drag first.
func TestScrollbarMarks(t *testing.T) {
	mark, markHover := style.RGB(90, 100, 110), style.RGB(220, 120, 10)
	var hovered []int
	var clicked []int
	var anchors []Rect
	tt, sc := scrollerTester(ScrollbarStyle{
		TrackWidth: 20, ThumbWidth: 8, MinLength: 24,
		Track: style.RGB(240, 240, 240), Thumb: style.RGB(200, 200, 200),
	}, func(sc Element) {
		sc.ScrollMarks([]ScrollMark{
			{At: 0, Color: mark, Hover: markHover},
			{At: 150, Color: mark, Hover: markHover},
			{At: 300, Color: mark, Hover: markHover},
		})
		sc.OnScrollMarkHover(func(i int, anchor Rect) {
			hovered = append(hovered, i)
			anchors = append(anchors, anchor)
		})
		sc.OnScrollMarkClick(func(i int) { clicked = append(clicked, i) })
	})
	id := sc.node()
	g := tt.e.barGeometry(id, tt.e.absRect(id))
	if g.contentH != 400 || g.viewH != 100 {
		t.Fatalf("geometry view=%v content=%v, want 100/400", g.viewH, g.contentH)
	}
	at := func(x, y float32) color.RGBA { return pixelAt(tt.Image(), 140, x, y) }
	// Pointer inside the container but not near a mark: the bar shows, the
	// mark at At=150 paints at the middle of the inner track.
	tt.MoveTo(Point{50, 50})
	along, ok := g.markAlong(ScrollMark{At: 150})
	if !ok {
		t.Fatal("mark At=150 has no position")
	}
	r, _ := g.markRect(ScrollMark{At: 150, Color: mark}, false)
	if got := at(r.X+r.W/2, along); got != asRGBA(mark) {
		t.Fatalf("mark pixel at (%v, %v) = %v, want %v", r.X+r.W/2, along, got, mark)
	}
	if len(hovered) != 0 {
		t.Fatalf("hover fired away from marks: %v", hovered)
	}

	// Hovering the mark reports its index and an anchor near the bar; it
	// paints in Hover color.
	tt.MoveTo(Point{90, along})
	if len(hovered) == 0 || hovered[len(hovered)-1] != 1 {
		t.Fatalf("hovering mark 1 reported %v", hovered)
	}
	if a := anchors[len(anchors)-1]; !a.Contains(Point{90, along}) {
		t.Errorf("mark anchor %v does not cover the pointer", a)
	}
	if got := at(r.X+r.W/2, along); got != asRGBA(markHover) {
		t.Errorf("hovered mark pixel = %v, want %v", got, markHover)
	}

	// A press outside the thumb on the mark activates it and does not page.
	tt.Press(Point{90, along}, 0)
	tt.Release(Point{90, along})
	if len(clicked) != 1 || clicked[0] != 1 {
		t.Fatalf("mark press clicked %v, want [1]", clicked)
	}
	if tt.e.ext[id].scrollY != 0 {
		t.Errorf("mark press scrolled content to %v", tt.e.ext[id].scrollY)
	}

	// Moving off the track reports -1.
	tt.MoveTo(Point{50, 50})
	if len(hovered) == 0 || hovered[len(hovered)-1] != -1 {
		t.Fatalf("leaving the mark reported %v, want -1 last", hovered)
	}

	// A press on the thumb drags, even with a mark under it, and does not
	// activate the mark.
	beforeClicks := len(clicked)
	tx, ty := g.v.X+g.v.W/2, g.v.Y+g.v.H/2
	tt.Press(Point{tx, ty}, 0)
	if tt.e.barDrag.id != id {
		t.Fatal("pressing the thumb did not start a drag")
	}
	tt.MoveTo(Point{tx, ty + 10})
	tt.Release(Point{tx, ty + 10})
	if len(clicked) != beforeClicks {
		t.Errorf("dragging the thumb activated marks: %v", clicked)
	}
	if tt.e.ext[id].scrollY <= 0 {
		t.Error("dragging the thumb did not scroll")
	}
}

// RowOffset reports where a list's row starts in its content and its height.
func TestListRowOffset(t *testing.T) {
	items := ints(50)
	var l *ListElement[int, int]
	NewTester(func() {
		l = List(items, self, func(i int, r ListRow) {}).RowHeight(20)
	}, 200, 100)
	top, h, ok := l.RowOffset(3)
	if !ok || top != 60 || h != 20 {
		t.Fatalf("RowOffset(3) = %v, %v, %v; want 60, 20, true", top, h, ok)
	}
	if _, _, ok := l.RowOffset(50); ok {
		t.Error("RowOffset out of range reported ok")
	}
}
