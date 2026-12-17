package ui

import "github.com/egoist/mygo/style"

// Scrollbar is the scroll bar of a view that scrolls itself rather than
// through a scroll container, as a code editor or a terminal does, laid
// out and painted as a scroll container's are, so that every bar of an app
// looks alike and follows the theme (Theme.Scrollbar, ScrollbarWidth and
// ScrollbarStyle).
//
// The view paints the bar with Painter.Scrollbar while it shows it, as a
// scroll container shows its own while the pointer is over it or drags a
// thumb, and maps a drag of the thumb to an offset with Thumb and
// OffsetAt.
//
//	bar := ui.Scrollbar{Box: r, View: viewH, Content: contentH, Offset: scrollY}
//	if hovered || dragging {
//		p.Scrollbar(bar, ui.ScrollbarState{Hovered: hovered, Dragging: dragging})
//	}
type Scrollbar struct {
	// Box is the view the bar runs along, at its right edge, or its
	// bottom edge for a horizontal bar, in the coordinates the bar is
	// painted or hit tested in.
	Box Rect
	// Horizontal makes the bar run along the bottom, scrolling sideways.
	Horizontal bool
	// View is the length of the content the view shows, Content the
	// length of all of it, and Offset how far it is scrolled, in any
	// unit, as rows of a terminal's scrollback: the bar shows nothing
	// unless Content is longer than View.
	View, Content, Offset float32
	// Style is how the bar looks: its track and thumb colors, widths,
	// corners and shortest thumb. Its zero fields follow the theme, as
	// Theme.ScrollbarStyle does; a view that paints its own bar sets it
	// to the style it resolves, so that Thumb and OffsetAt lay out the
	// same thumb Painter.Scrollbar paints.
	Style ScrollbarStyle
}

// ScrollbarStyle is how scroll bars look: the widths of their bars and
// thumbs, how round their corners are, the shortest thumb, and the colors
// of their tracks and thumbs at rest, hovered and dragged. A zero field
// follows the theme: Theme.ScrollbarStyle, and Theme.Scrollbar and
// Theme.ScrollbarWidth for the thumb's color and width.
//
// Set it in a theme for every scroll bar of the app, on a scroll container
// (Element.ScrollbarStyle) for that container's, or on a view that paints
// its own bar (Scrollbar.Style).
//
//	// As VS Code's editor: a 14 DIP square thumb in a 14 DIP bar, flush
//	// with its ends.
//	t.ScrollbarStyle = ui.ScrollbarStyle{
//		TrackWidth: 14, ThumbWidth: 14, Square: true, Flush: true, MinLength: 20,
//		Thumb:  s.RGBA(121, 121, 121, 0.4),
//		Hover:  s.RGBA(100, 100, 100, 0.7),
//		Active: s.RGBA(191, 191, 191, 0.4),
//	}
type ScrollbarStyle struct {
	// TrackWidth is the width of the bar's track and hit area, in DIPs. 0 is
	// ThumbWidth + 6, the thumb with 3 DIPs on either side.
	TrackWidth float32
	// ThumbWidth is the width of the thumb, in DIPs. 0 is the theme's
	// ScrollbarWidth, 6 by default.
	ThumbWidth float32
	// Radius rounds the thumb's corners, in DIPs. 0 is half ThumbWidth,
	// unless Square.
	Radius float32
	// Square leaves the thumb's corners square, as VS Code's scroll bar
	// does. A Radius set with it rounds them instead.
	Square bool
	// Flush leaves no gap between the thumb and the ends of its track, as
	// VS Code's scroll bar; otherwise it keeps 2 DIPs clear at each end.
	Flush bool
	// MinLength is the shortest the thumb gets, in DIPs. 0 is 24.
	MinLength float32
	// MaxLengthRatio caps the thumb's length to that fraction of the track's
	// inner length, in (0, 1]; 0 (the default) leaves it uncapped, and 1
	// overrides a theme's cap to uncapped. MinLength still holds as a floor,
	// clamped to the track.
	MaxLengthRatio float32
	// HoverWidth is the width of the thumb while the pointer is near the
	// bar or drags it, in DIPs. 0 is min(TrackWidth, ThumbWidth+4). A
	// container's track shows while the pointer is near its bar, and its
	// thumb keeps this width while dragged, darkening instead.
	HoverWidth float32
	// HoverZone is how far into the view, from a bar's inner edge, the
	// pointer counts as near it, in DIPs. 0 is 16.
	HoverZone float32
	// Track fills the bar behind the thumb while the pointer is near it, or
	// while it is kept; an unset color paints none.
	Track style.Color
	// Thumb colors the thumb at rest, Hover while the pointer is near or
	// over the bar (or while kept), and Active while it is dragged. An
	// unset Thumb takes the theme's Scrollbar; unset Hover and Active take
	// Thumb.
	Thumb, Hover, Active style.Color
}

// ScrollMark is one mark on a scroll container's bar: where choosing it
// scrolls to, and how it paints. Marks are drawn on the bar and hit-tested
// within it; a press on the thumb still drags, and a press on a mark
// outside the thumb calls the container's OnScrollMarkClick callback.
//
//	ui.List(rows, key, row).Scroll...
//	el.ScrollMarks([]ui.ScrollMark{{At: 120, Color: c}})
type ScrollMark struct {
	// At is the offset into the content, in DIPs along the bar's axis, from
	// the start (0) to the end (Content-View): the position choosing the
	// mark scrolls to. A mark whose content moves, as a row of a virtual
	// list, returns it from Pos instead.
	At float32
	// Pos returns the mark's offset when it changes with layout, such as a
	// virtual list row's top; when set it wins over At. It runs while
	// painting and hit testing, so keep it cheap and read settled layout.
	Pos func() float32
	// Horizontal places the mark on the horizontal bar instead of the
	// vertical one.
	Horizontal bool
	// Color paints the mark, and Hover paints it while hovered; unset
	// Color is the theme's Border, unset Hover the theme's Accent.
	Color, Hover style.Color
}

func (m ScrollMark) offset() float32 {
	if m.Pos != nil {
		return m.Pos()
	}
	return m.At
}

// Resolve returns s with its zero fields filled from t, as Painter.Scrollbar
// and scroll containers paint it: TrackWidth is ThumbWidth + 6, ThumbWidth
// the theme's ScrollbarWidth, Radius half ThumbWidth (or 0 with Square),
// MinLength 24, Thumb the theme's Scrollbar, and Hover and Active Thumb,
// the theme's colors resolved. A nil t is the light theme.
func (s ScrollbarStyle) Resolve(t *Theme) ScrollbarStyle {
	if t == nil {
		t = LightTheme()
	}
	// The theme's style comes first; s overrides what it sets.
	base := t.ScrollbarStyle
	if s.TrackWidth > 0 {
		base.TrackWidth = s.TrackWidth
	}
	if s.ThumbWidth > 0 {
		base.ThumbWidth = s.ThumbWidth
	}
	if s.Square {
		base.Square, base.Radius = true, 0
	}
	if s.Radius != 0 {
		base.Radius, base.Square = s.Radius, false
	}
	if s.Flush {
		base.Flush = true
	}
	if s.MinLength > 0 {
		base.MinLength = s.MinLength
	}
	if s.MaxLengthRatio > 0 {
		base.MaxLengthRatio = s.MaxLengthRatio
	}
	if s.HoverWidth > 0 {
		base.HoverWidth = s.HoverWidth
	}
	if s.HoverZone > 0 {
		base.HoverZone = s.HoverZone
	}
	for _, c := range [...]struct{ from, to *style.Color }{{&s.Track, &base.Track}, {&s.Thumb, &base.Thumb}, {&s.Hover, &base.Hover}, {&s.Active, &base.Active}} {
		if c.from.IsSet() {
			*c.to = *c.from
		}
	}
	thumbWidth := base.ThumbWidth
	if thumbWidth <= 0 {
		thumbWidth = t.ScrollbarWidth
		if thumbWidth <= 0 {
			thumbWidth = 6
		}
	}
	width := base.TrackWidth
	if width <= 0 {
		width = thumbWidth + 6
	}
	thumbWidth = min(thumbWidth, width)
	radius := base.Radius
	switch {
	case radius > 0:
	case base.Square:
		radius = 0
	default:
		radius = thumbWidth / 2
	}
	minLength := base.MinLength
	if minLength <= 0 {
		minLength = 24
	}
	maxLengthRatio := base.MaxLengthRatio
	if maxLengthRatio > 1 {
		maxLengthRatio = 1
	} else if maxLengthRatio < 0 {
		maxLengthRatio = 0
	}
	hoverWidth := base.HoverWidth
	if hoverWidth <= 0 {
		hoverWidth = thumbWidth + 4
	}
	hoverWidth = min(max(hoverWidth, thumbWidth), width)
	hoverZone := base.HoverZone
	if hoverZone <= 0 {
		hoverZone = 16
	}
	thumb := base.Thumb
	if !thumb.IsSet() {
		thumb = t.Scrollbar
	}
	thumb = t.Resolve(thumb)
	hover, active := thumb, thumb
	if base.Hover.IsSet() {
		hover = t.Resolve(base.Hover)
	}
	if base.Active.IsSet() {
		active = t.Resolve(base.Active)
	}
	track := base.Track
	if track.IsSet() {
		track = t.Resolve(track)
	}
	return ScrollbarStyle{
		TrackWidth: width, ThumbWidth: thumbWidth, Radius: radius, Square: base.Square, Flush: base.Flush,
		MinLength: minLength, MaxLengthRatio: maxLengthRatio, HoverWidth: hoverWidth, HoverZone: hoverZone,
		Track: track, Thumb: thumb, Hover: hover, Active: active,
	}
}

// ScrollbarState is how a Scrollbar paints: Dragging while the pointer
// drags its thumb, which widens it, as a scroll container's; Hovered while
// the pointer is over the bar, which colors it as Hover does; Color, if
// set, colors it for a view whose colors are not the theme's, as a
// terminal's, in place of the style's thumb colors.
type ScrollbarState struct {
	Dragging bool
	Hovered  bool
	Color    style.Color
}

// Scrolls reports whether the bar has anywhere to scroll, and so shows.
func (s Scrollbar) Scrolls() bool { return s.Content > s.View+0.5 }

// along returns where the track starts along the bar, and its length.
func (s Scrollbar) along() (pos, track float32) {
	if s.Horizontal {
		return s.Box.X, max(s.Box.W, 0)
	}
	return s.Box.Y, max(s.Box.H, 0)
}

// Thumb returns where the thumb starts along the bar, as Box's X for a
// horizontal bar, else its Y, and how long it is.
func (s Scrollbar) Thumb() (start, length float32) {
	pos, track := s.along()
	return scrollThumb(pos, track, s.View, max(s.Content, s.View), s.Offset, s.Style.MinLength, s.Style.MaxLengthRatio, s.Style.inset())
}

// OffsetAt returns the offset that brings the thumb's start to start, as
// the thumb is dragged, within the content.
func (s Scrollbar) OffsetAt(start float32) float32 {
	pos, track := s.along()
	_, length := s.Thumb()
	inset := s.Style.inset()
	travel := track - 2*inset - length
	reach := s.Content - s.View
	if travel <= 0 || reach <= 0 {
		return 0
	}
	return max(0, min((start-pos-inset)/travel, 1)) * reach
}

// inset is the gap between the thumb and each end of its track.
func (s ScrollbarStyle) inset() float32 {
	if s.Flush {
		return 0
	}
	return 2
}

// trackRect returns the track's box, the width of st across.
func (s Scrollbar) trackRect(st ScrollbarStyle) Rect {
	if s.Horizontal {
		return Rect{s.Box.X, s.Box.Y + s.Box.H - st.TrackWidth, s.Box.W, st.TrackWidth}
	}
	return Rect{s.Box.X + s.Box.W - st.TrackWidth, s.Box.Y, st.TrackWidth, s.Box.H}
}

// thumbRect returns the thumb's box, ThumbWidth across, in the middle of
// the bar.
func (s Scrollbar) thumbRect(st ScrollbarStyle) Rect {
	return s.thumbRectWidth(st, st.ThumbWidth)
}

// thumbRectWidth returns the thumb's box w DIPs across, in the middle of
// the bar.
func (s Scrollbar) thumbRectWidth(st ScrollbarStyle, w float32) Rect {
	pos, track := s.along()
	at, length := scrollThumb(pos, track, s.View, max(s.Content, s.View), s.Offset, st.MinLength, st.MaxLengthRatio, st.inset())
	across := (st.TrackWidth - w) / 2
	if s.Horizontal {
		return Rect{at, s.Box.Y + s.Box.H - st.TrackWidth + across, length, w}
	}
	return Rect{s.Box.X + s.Box.W - st.TrackWidth + across, at, w, length}
}

// Scrollbar paints the track and thumb of a scroll bar, as a scroll
// container's, if it has anywhere to scroll.
func (p *Painter) Scrollbar(s Scrollbar, st ScrollbarState) {
	p.ScrollbarTrack(s)
	p.ScrollbarThumb(s, st)
}

// ScrollbarTrack paints the track of a scroll bar, if its style has one,
// under what a view draws on the bar: a view with marks on its bar paints
// the track, then the marks, then the thumb (ScrollbarThumb).
func (p *Painter) ScrollbarTrack(s Scrollbar) {
	if !s.Scrolls() {
		return
	}
	st := s.Style.Resolve(p.e.theme)
	if st.Track.A > 0 {
		p.Fill(s.trackRect(st), st.Track, 0)
	}
}

// ScrollbarThumb paints the thumb of a scroll bar, as a scroll container's,
// if it has anywhere to scroll.
func (p *Painter) ScrollbarThumb(s Scrollbar, state ScrollbarState) {
	if !s.Scrolls() {
		return
	}
	st := s.Style.Resolve(p.e.theme)
	c := st.Thumb
	if state.Color.IsSet() {
		// As faint as the theme's, which High Contrast makes bolder.
		c = p.e.theme.Resolve(state.Color).Alpha(float32(st.Thumb.A) / 255)
		st.Hover, st.Active = c, c
	}
	w := st.ThumbWidth
	switch {
	case state.Dragging:
		c, w = st.Active, st.HoverWidth
	case state.Hovered:
		c, w = st.Hover, st.HoverWidth
	}
	radius := st.Radius
	if radius > 0 {
		radius += (w - st.ThumbWidth) / 2
	}
	p.scrollThumbFill(s.thumbRectWidth(st, w), c, radius)
}

// scrollThumbFill paints a thumb at bar with radius.
func (p *Painter) scrollThumbFill(bar Rect, c style.Color, radius float32) {
	half := bar.W / 2
	if bar.W > bar.H {
		half = bar.H / 2
	}
	p.Fill(bar, c, min(radius, half))
}

// scrollThumb returns where the thumb starts and how long it is along a
// track starting at pos, track long, for a view of content of size content
// scrolled by offset, no shorter than minLength (clamped to the track),
// capped to maxLengthRatio of the inner track when in (0, 1), and inset
// from each end of the track.
func scrollThumb(pos, track, view, content, offset, minLength, maxLengthRatio, inset float32) (start, length float32) {
	if minLength <= 0 {
		minLength = 24
	}
	inner := max(track-2*inset, 0)
	thumb := inner * view / max(content, 1e-6)
	if maxLengthRatio > 0 && maxLengthRatio < 1 {
		thumb = min(thumb, inner*maxLengthRatio)
	}
	thumb = min(max(thumb, minLength), inner)
	travel := inner - thumb
	at := float32(0)
	if content > view {
		at = max(0, min(travel*offset/(content-view), travel))
	}
	return pos + inset + at, thumb
}

// The scroll bars of scroll containers: shown while the pointer is over
// the container or drags a thumb (or always, KeepScrollbars), as AppKit's
// overlay scrollers, their thumbs dragged and their tracks paging.

// barConf is how a scroll container's bars show (nodeExt.bars): nil for
// as the theme says, on hover, on both axes.
type barConf struct {
	style     *ScrollbarStyle
	inset     style.Edges
	hide      uint8
	keep      bool
	marks     []ScrollMark
	markHover func(index int, anchor Rect)
	markClick func(index int)
}

const (
	barHideAll = 1 << iota
	barHideX
	barHideY
)

// barsOf returns the bars' configuration of id, made the first time.
func (e *engine) barsOf(id nodeID) *barConf {
	x := e.x(id)
	if x.bars == nil {
		x.bars = &barConf{}
	}
	return x.bars
}

// ScrollbarStyle styles this scroll container's scroll bars, as a theme's
// ScrollbarStyle does every scroll bar: their track and thumb colors, the
// widths of their bars and thumbs, their corners and shortest thumb. Its
// zero fields follow the theme's. It applies to the element's own bars,
// not inherited, and to those of a List, a Table or a Tree.
//
//	// As VS Code's editor: a 14 DIP square thumb in a 14 DIP bar, flush
//	// with its ends.
//	ui.ScrollView().ScrollbarStyle(ui.ScrollbarStyle{
//		TrackWidth: 14, ThumbWidth: 14, Square: true, Flush: true, MinLength: 20,
//		Thumb:  s.RGBA(121, 121, 121, 0.4),
//		Hover:  s.RGBA(100, 100, 100, 0.7),
//		Active: s.RGBA(191, 191, 191, 0.4),
//	})
func (el Element) ScrollbarStyle(st ScrollbarStyle) Element {
	if id := el.node(); id != 0 {
		el.c.e.barsOf(id).style = &st
		el.c.e.mark(id, dirtyPaint)
	}
	return el
}

// ScrollbarInsets moves a scroll container's scroll bars in from its
// edges: the vertical bar runs from in.Top below its top to in.Bottom
// above its bottom, in.Right in from its right, and the horizontal bar
// from in.Left to in.Right in, in.Bottom up. A bar keeps clear so of what
// floats over the content, as a toolbar the content scrolls under, which
// AppKit's scrollerInsets and UIKit's scroll indicator insets do:
//
//	ui.ScrollView().Style(s.Padding(64, 16, 16)).ScrollbarInsets(s.Pad(64, 0, 0))
func (el Element) ScrollbarInsets(in style.Edges) Element {
	if id := el.node(); id != 0 {
		el.c.e.barsOf(id).inset = in
		el.c.e.mark(id, dirtyPaint)
	}
	return el
}

// Scrollbars shows or hides the scroll bars of this scroll container, and
// their targets for the pointer: they show while the pointer is over it by
// default. Hidden, the wheel, ScrollTo, the keyboard's focus and assistive
// technology still scroll it.
func (el Element) Scrollbars(visible bool) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		was := e.barUnder(id)
		b := e.barsOf(id)
		b.hide &^= barHideAll
		if !visible {
			b.hide |= barHideAll
			e.endBarDrag(id)
			e.clearBarFlash(id)
		}
		e.barsChanged(id, was)
	}
	return el
}

// barUnder reports whether the pointer is over a bar of id, or drags
// its thumb.
func (e *engine) barUnder(id nodeID) bool {
	return e.barOver == id || e.barDrag.id == id
}

// barsChanged paints id's bars anew as they show or hide; was, the
// pointer was over one, which, hidden, takes it no more: what is under it
// takes it, with its cursor, though the pointer did not move.
func (e *engine) barsChanged(id nodeID, was bool) {
	e.mark(id, dirtyPaint)
	if was && e.pointerIn && e.barDrag.id != id {
		e.rehover()
		e.overBars(e.pointer)
	}
}

// ScrollbarAxes shows or hides the horizontal and vertical scroll bars of
// this scroll container on their own, both by default. Hiding the bar
// being dragged ends the drag. Scrollbars(false) hides both whatever it
// says.
func (el Element) ScrollbarAxes(horizontal, vertical bool) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		was := e.barUnder(id)
		b := e.barsOf(id)
		b.hide &= barHideAll
		if !horizontal {
			b.hide |= barHideX
		}
		if !vertical {
			b.hide |= barHideY
		}
		if !horizontal && !vertical {
			e.clearBarFlash(id)
		}
		if d := e.barDrag; d.id == id && (d.horizontal && !horizontal || !d.horizontal && !vertical) {
			e.endBarDrag(id)
		}
		e.barsChanged(id, was)
	}
	return el
}

// KeepScrollbars keeps this scroll container's scroll bars showing while
// its content overflows it, with the pointer over it or not, rather than
// only while it is hovered or a bar is dragged: a view whose place in its
// content matters, as a long diff filling a window, shows how far along it
// is. The bars look and take presses as they do on hover; Scrollbars and
// ScrollbarAxes still hide them.
func (el Element) KeepScrollbars(keep bool) Element {
	if id := el.node(); id != 0 {
		el.c.e.barsOf(id).keep = keep
		if keep {
			el.c.e.clearBarFlash(id)
		}
		el.c.e.mark(id, dirtyPaint)
	}
	return el
}

// ScrollMarks puts marks on this scroll container's bars, at content
// offsets (ScrollMark): each is painted as a short tick across the bar and
// takes the pointer near it for hover and click callbacks. Replacing the
// marks while one is hovered leaves the hover callback to clear it.
func (el Element) ScrollMarks(marks []ScrollMark) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		b := e.barsOf(id)
		b.marks = marks
		if e.markOver == id && (e.markOverIndex < 0 || e.markOverIndex >= len(marks)) {
			e.clearMarkOver()
		}
		e.mark(id, dirtyPaint)
	}
	return el
}

// OnScrollMarkHover tells fn which mark is hovered, by index into the
// marks given to ScrollMarks, with the mark's anchor box in window DIPs;
// index -1 says none is, as the pointer leaves the bar or starts a drag.
// Set it on the same element as ScrollMarks.
func (el Element) OnScrollMarkHover(fn func(index int, anchor Rect)) Element {
	if id := el.node(); id != 0 {
		el.c.e.barsOf(id).markHover = fn
	}
	return el
}

// OnScrollMarkClick tells fn that the mark at index was pressed outside
// the thumb; the app scrolls the container where the mark stands.
func (el Element) OnScrollMarkClick(fn func(index int)) Element {
	if id := el.node(); id != 0 {
		el.c.e.barsOf(id).markClick = fn
	}
	return el
}

// barDrag is a thumb of a scroll container's bar the pointer drags.
type barDrag struct {
	id         nodeID
	horizontal bool
	// start is where the pointer pressed along the bar, from the offset
	// then, and travel how far the thumb goes for reach, how far the
	// content does.
	start, from, travel, reach float32
}

// scrollGeometry is where the scroll bars of a container go.
type scrollGeometry struct {
	vertical, horizontal bool
	// v and h are the thumbs, vTrack and hTrack the tracks they move on.
	v, h, vTrack, hTrack Rect
	style                ScrollbarStyle
	// The views' and contents' lengths and the offsets along each axis.
	viewW, viewH, contentW, contentH, offX, offY float32
}

// markAlong returns where a mark sits along its bar and whether its axis
// scrolls, from offset 0 at the inner track's start to reach at its end.
func (g scrollGeometry) markAlong(m ScrollMark) (along float32, ok bool) {
	horizontal := m.Horizontal
	if horizontal {
		if !g.horizontal || g.contentW <= g.viewW+0.5 {
			return 0, false
		}
		inset := g.style.inset()
		inner := max(g.hTrack.W-2*inset, 0)
		if inner <= 0 {
			return 0, false
		}
		reach := g.contentW - g.viewW
		frac := max(0, min(m.offset()/reach, 1))
		return g.hTrack.X + inset + frac*inner, true
	}
	if !g.vertical || g.contentH <= g.viewH+0.5 {
		return 0, false
	}
	inset := g.style.inset()
	inner := max(g.vTrack.H-2*inset, 0)
	if inner <= 0 {
		return 0, false
	}
	reach := g.contentH - g.viewH
	frac := max(0, min(m.offset()/reach, 1))
	return g.vTrack.Y + inset + frac*inner, true
}

// markRect returns the tick of mark m, hover when hovered, and whether it
// shows.
func (g scrollGeometry) markRect(m ScrollMark, hover bool) (Rect, bool) {
	along, ok := g.markAlong(m)
	if !ok {
		return Rect{}, false
	}
	if m.Horizontal {
		w := float32(2)
		if hover {
			w = 3
		}
		span := min(max(g.hTrack.H-2, 4), 8)
		cy := g.hTrack.Y + g.hTrack.H/2
		return Rect{along - w/2, cy - span/2, w, span}, true
	}
	h := float32(2)
	if hover {
		h = 3
	}
	span := min(max(g.vTrack.W-2, 4), 8)
	cx := g.vTrack.X + g.vTrack.W/2
	return Rect{cx - span/2, along - h/2, span, h}, true
}

// markNear returns the mark of g nearest along within tolerance DIPs of
// at, preferring one on the requested axis.
func (g scrollGeometry) markNear(marks []ScrollMark, horizontal bool, at, tolerance float32) (index int, along float32, ok bool) {
	best := tolerance
	index = -1
	for i, m := range marks {
		if m.Horizontal != horizontal {
			continue
		}
		pos, shown := g.markAlong(m)
		if !shown {
			continue
		}
		d := pos - at
		if d < 0 {
			d = -d
		}
		if d <= best {
			best, index, along, ok = d, i, pos, true
		}
	}
	return index, along, ok
}

// markAt returns the scroll container in the chain from id with a mark
// near p on its shown bar, the axis, its index and an anchor box around it.
func (e *engine) markAt(id nodeID, p Point) (nodeID, uint8, int, Rect) {
	if e.barDrag.id != 0 {
		return 0, 0, -1, Rect{}
	}
	for a := id; a != 0; a = e.n(a).parent {
		xe := e.ext[a]
		if xe == nil || e.n(a).kind == kindGroup {
			continue
		}
		if _, own := xe.widget.(ownBars); own {
			continue
		}
		conf := xe.bars
		if conf == nil || len(conf.marks) == 0 {
			continue
		}
		if e.touch != nil && e.lastTouch || !e.overflowing(a) || !e.barsShown(a, xe) {
			continue
		}
		box, at := e.absRect(a), e.unpose(a, p)
		if !box.Contains(at) {
			continue
		}
		g := e.barGeometry(a, box)
		zone := g.style.HoverZone
		if g.vertical {
			r := Rect{g.vTrack.X - zone, g.vTrack.Y, g.vTrack.W + 2*zone, g.vTrack.H}
			if r.Contains(at) {
				if idx, along, ok := g.markNear(conf.marks, false, at.Y, 5); ok {
					return a, 1, idx, Rect{g.vTrack.X, along - 6, g.vTrack.W, 12}
				}
			}
		}
		if g.horizontal {
			r := Rect{g.hTrack.X, g.hTrack.Y - zone, g.hTrack.W, g.hTrack.H + 2*zone}
			if r.Contains(at) {
				if idx, along, ok := g.markNear(conf.marks, true, at.X, 5); ok {
					return a, 2, idx, Rect{along - 6, g.hTrack.Y, 12, g.hTrack.H}
				}
			}
		}
	}
	return 0, 0, -1, Rect{}
}

// clearMarkOver forgets the hovered mark, telling its container index -1.
func (e *engine) clearMarkOver() {
	if e.markOver == 0 {
		return
	}
	old := e.markOver
	e.markOver, e.markOverAxis, e.markOverIndex = 0, 0, -1
	if int(old) < len(e.nodes) && e.n(old).flags&flagRemoved == 0 {
		e.mark(old, dirtyPaint)
		if b := e.ext[old].bars; b != nil && b.markHover != nil {
			fn := b.markHover
			e.handle(func() { fn(-1, Rect{}) })
		}
	}
}

// barGeometry returns where the bars of the scroll container id, whose box
// is box, go: those of the axes it scrolls that overflow and show, which
// leave each other the corner where both overflow. Right to left, the vertical
// bar is on the left, as in browsers, Flutter and GTK, and the corner at
// the bottom left. A container taller than the clip around it keeps its
// horizontal bar at the bottom of what shows, as a sticky footer, while the
// bar keeps mapping the whole of its own box.
func (e *engine) barGeometry(id nodeID, box Rect) scrollGeometry {
	var g scrollGeometry
	xe := e.ext[id]
	if xe == nil {
		return g
	}
	conf := xe.bars
	var own ScrollbarStyle
	var hide uint8
	var in style.Edges
	if conf != nil {
		if conf.style != nil {
			own = *conf.style
		}
		hide, in = conf.hide, conf.inset
	}
	if hide&barHideAll != 0 {
		return g
	}
	vis := box.Intersect(e.clipOf(id))
	if vis.Empty() {
		return g
	}
	rtl := e.rtlAt(id)
	in = in.Physical(rtl)
	g.style = own.Resolve(e.theme)
	sx, sy := e.style(id).scrolls()
	g.viewW, g.viewH = box.W, box.H
	g.contentW, g.contentH = xe.contentW, xe.contentH
	g.offX, g.offY = xe.scrollX, xe.scrollY
	if xe.virt != nil {
		off, content, view := xe.virt.bar()
		sy = true
		g.viewH, g.contentH, g.offY = float32(view), float32(content), float32(off)
		if sb, ok := xe.virt.(sideBar); ok {
			// Rows wider than the view (RowWidth) scroll sideways.
			if off, content, view := sb.barX(); content > view+0.5 && view > 0 {
				sx = true
				g.viewW, g.contentW, g.offX = float32(view), float32(content), float32(off)
			}
		}
	}
	overY := sy && g.contentH > g.viewH+0.5 && g.viewH > 0
	overX := sx && g.contentW > g.viewW+0.5 && g.viewW > 0
	g.vertical = overY && hide&barHideY == 0
	g.horizontal = overX && hide&barHideX == 0
	width, thumb := g.style.TrackWidth, g.style.ThumbWidth
	corner := float32(0)
	if overY && overX {
		// A bar ScrollbarAxes hides keeps its corner: the other does not
		// grow into it.
		// The bars overlap by 3 DIPs, as the thumb's inset from the edge.
		corner = max(width-3, 0)
	}
	top, right, bottom, left := in.Top, in.Right, in.Bottom, in.Left
	if g.vertical {
		track := max(box.H-top-bottom-corner, 0)
		x := box.X + box.W - right - width
		if rtl {
			x = box.X + left
		}
		g.vTrack = Rect{x, box.Y + top, width, track}
		at, length := scrollThumb(box.Y+top, track, g.viewH, g.contentH, g.offY, g.style.MinLength, g.style.MaxLengthRatio, g.style.inset())
		g.v = Rect{x + (width-thumb)/2, at, thumb, length}
	}
	if g.horizontal {
		track := max(box.W-left-right-corner, 0)
		x := box.X + left
		if rtl {
			x += corner
		}
		bottomEdge := min(box.Y+box.H, vis.Y+vis.H)
		y := max(bottomEdge-bottom-width, vis.Y)
		g.hTrack = Rect{x, y, track, width}
		at, length := scrollThumb(x, track, g.viewW, g.contentW, g.offX, g.style.MinLength, g.style.MaxLengthRatio, g.style.inset())
		g.h = Rect{at, y + (width-thumb)/2, length, thumb}
	}
	return g
}

// hovers reports whether the pointer is over id: id is the node under it
// or holds it.
func (e *engine) hovers(id nodeID) bool {
	for a := e.under; a != 0; a = e.n(a).parent {
		if a == id {
			return true
		}
	}
	return false
}

// barsShown reports whether the scroll container id shows its bars to
// the pointer: kept, preferred always visible by the desktop, hovered, or
// with its thumb or the thumb of one inside it dragged.
func (e *engine) barsShown(id nodeID, xe *nodeExt) bool {
	if e.touch != nil && e.lastTouch {
		// A finger shows its indicators as it moves the content.
		return false
	}
	if b := xe.bars; b != nil {
		if b.hide&barHideAll != 0 {
			return false
		}
		if b.keep {
			return true
		}
	}
	if e.prefs.AlwaysShowScrollbars {
		return true
	}
	return e.hovers(id) || e.barDrag.id != 0 && e.inside(e.barDrag.id, id)
}

// scrollbars paints the bars of the scroll container id, which paints at
// box: on a touch screen, its thin indicators as alpha says while it
// moves; elsewhere, its bars while they show or fade after scrolling.
func (p *Painter) scrollbars(id nodeID, box Rect, xe *nodeExt, alpha float32) {
	e := p.e
	shown := e.barsShown(id, xe)
	flash := float32(0)
	if !shown && (e.touch == nil || !e.lastTouch) {
		flash = e.barFlashAlpha(id)
	}
	if e.touch == nil && !shown && flash <= 0 {
		return
	}
	// Where fingers are, a mouse or a trackpad over it shows the bars too.
	touch := e.touch != nil && !shown && flash <= 0
	g := e.barGeometry(id, box)
	if !g.vertical && !g.horizontal {
		return
	}
	st := g.style
	switch {
	case touch:
		// A finger shows the thumbs, on no track, for a moment as it moves
		// the content, and they fade.
		st.Track = style.Color{}
		st.Thumb = st.Thumb.Alpha(alpha)
		st.Hover, st.Active = st.Thumb, st.Thumb
	case !shown && flash < 1:
		st.Track = st.Track.Alpha(flash)
		st.Thumb = st.Thumb.Alpha(flash)
		st.Hover = st.Hover.Alpha(flash)
		st.Active = st.Active.Alpha(flash)
	}
	keep := xe.bars != nil && xe.bars.keep
	d := e.barDrag
	dragV, dragH := d.id == id && !d.horizontal, d.id == id && d.horizontal
	// The pointer near a bar thickens it and shows its track; so does a
	// kept bar, as it looks as on hover. Its thumb drags at HoverWidth and
	// darkens to Active instead of growing another step.
	peekV := keep || e.barOver == id && e.barOverAxis&1 != 0
	peekH := keep || e.barOver == id && e.barOverAxis&2 != 0
	showTrackV, showTrackH := peekV || dragV, peekH || dragH
	if st.Track.A > 0 {
		if g.vertical && showTrackV {
			p.Fill(g.vTrack, st.Track, 0)
		}
		if g.horizontal && showTrackH {
			p.Fill(g.hTrack, st.Track, 0)
		}
	}
	thumbW := func(peek, drag bool) float32 {
		if drag || peek {
			return st.HoverWidth
		}
		return st.ThumbWidth
	}
	thumbC := func(peek, drag bool) style.Color {
		switch {
		case drag:
			return st.Active
		case peek:
			return st.Hover
		default:
			return st.Thumb
		}
	}
	radiusFor := func(w float32) float32 {
		if st.Radius <= 0 {
			return 0
		}
		return st.Radius + (w-st.ThumbWidth)/2
	}
	if g.vertical {
		w := thumbW(peekV, dragV)
		v := Rect{g.vTrack.X + (g.vTrack.W-w)/2, g.v.Y, w, g.v.H}
		p.scrollThumbFill(v, thumbC(peekV, dragV), radiusFor(w))
	}
	if g.horizontal {
		w := thumbW(peekH, dragH)
		h := Rect{g.h.X, g.hTrack.Y + (g.hTrack.H-w)/2, g.h.W, w}
		p.scrollThumbFill(h, thumbC(peekH, dragH), radiusFor(w))
	}
	if b := xe.bars; b != nil && len(b.marks) > 0 && !touch {
		th := e.theme
		for i, m := range b.marks {
			hover := e.markOver == id && e.markOverIndex == i && e.markOverAxis == axisOfMark(m)
			rect, ok := g.markRect(m, hover)
			if !ok {
				continue
			}
			c := m.Color
			if !c.IsSet() {
				c = th.Border
			}
			if hover {
				c = m.Hover
				if !c.IsSet() {
					c = th.Accent
				}
			}
			c = th.Resolve(c).Alpha(markAlpha(!shown, flash))
			p.Fill(rect, c, 1)
		}
	}
}

func axisOfMark(m ScrollMark) uint8 {
	if m.Horizontal {
		return 2
	}
	return 1
}

func markAlpha(flashing bool, flash float32) float32 {
	if flashing && flash < 1 {
		if flash < 0 {
			return 0
		}
		return flash
	}
	return 1
}

// barAt returns the scroll container in the chain from id whose shown bar
// is at p, and which: 1 for the vertical one, 2 the horizontal; and its
// geometry.
func (e *engine) barAt(id nodeID, p Point) (nodeID, uint8, scrollGeometry) {
	for a := id; a != 0; a = e.n(a).parent {
		xe := e.ext[a]
		if xe == nil || e.n(a).kind == kindGroup {
			continue
		}
		ob, own := xe.widget.(ownBars)
		if own && e.touch != nil && e.lastTouch || !own && (!e.overflowing(a) || !e.barsShown(a, xe)) {
			continue
		}
		box, at := e.absRect(a), e.unpose(a, p)
		if !box.Contains(at) {
			continue
		}
		var g scrollGeometry
		if own {
			g = ob.ownBarGeometry(box)
		} else {
			g = e.barGeometry(a, box)
		}
		switch {
		case g.vertical && g.vTrack.Contains(at):
			return a, 1, g
		case g.horizontal && g.hTrack.Contains(at):
			return a, 2, g
		}
	}
	return 0, 0, scrollGeometry{}
}

// barNearAxes returns the scroll container in the chain from id whose
// shown bars p is near, within their HoverZone toward the view, and which
// axes: bit 0 for the vertical bar, bit 1 for the horizontal. Bars owned
// by custom widgets (ownBars) and touch input are left to barAt.
func (e *engine) barNearAxes(id nodeID, p Point) (nodeID, uint8, scrollGeometry) {
	for a := id; a != 0; a = e.n(a).parent {
		xe := e.ext[a]
		if xe == nil || e.n(a).kind == kindGroup {
			continue
		}
		if _, own := xe.widget.(ownBars); own {
			continue
		}
		if e.touch != nil && e.lastTouch || !e.overflowing(a) || !e.barsShown(a, xe) {
			continue
		}
		box, at := e.absRect(a), e.unpose(a, p)
		if !box.Contains(at) {
			continue
		}
		g := e.barGeometry(a, box)
		zone := g.style.HoverZone
		var mask uint8
		if g.vertical {
			r := Rect{g.vTrack.X - zone, g.vTrack.Y, g.vTrack.W + 2*zone, g.vTrack.H}
			if r.Contains(at) {
				mask |= 1
			}
		}
		if g.horizontal {
			r := Rect{g.hTrack.X, g.hTrack.Y - zone, g.hTrack.W, g.hTrack.H + 2*zone}
			if r.Contains(at) {
				mask |= 2
			}
		}
		if mask != 0 {
			return a, mask, g
		}
	}
	return 0, 0, scrollGeometry{}
}

// overBars follows the pointer at p over or near the bars and marks of
// the scroll containers it is in, thickening and coloring the bar under it
// and reporting the hovered mark.
func (e *engine) overBars(p Point) {
	id, axis := nodeID(0), uint8(0)
	if e.under != 0 {
		id, axis, _ = e.barAt(e.under, p)
		if nid, mask, _ := e.barNearAxes(e.under, p); nid != 0 {
			if id == 0 {
				id, axis = nid, mask
			} else if nid == id {
				axis |= mask
			}
		}
	}
	if id != e.barOver || axis != e.barOverAxis {
		if old := e.barOver; old != 0 && int(old) < len(e.nodes) && e.n(old).flags&flagRemoved == 0 {
			e.mark(old, dirtyPaint)
		}
		e.barOver, e.barOverAxis = id, axis
		if id != 0 {
			e.mark(id, dirtyPaint)
		}
		e.updateCursor()
	}

	mID, mAxis, mIndex, mAnchor := nodeID(0), uint8(0), -1, Rect{}
	if e.under != 0 {
		mID, mAxis, mIndex, mAnchor = e.markAt(e.under, p)
	}
	oldID, oldIndex := e.markOver, e.markOverIndex
	if oldID == 0 && mID == 0 {
		return
	}
	if oldID == mID && oldIndex == mIndex && e.markOverAxis == mAxis {
		return
	}
	e.markOver, e.markOverAxis, e.markOverIndex = mID, mAxis, mIndex
	if oldID != 0 && int(oldID) < len(e.nodes) && e.n(oldID).flags&flagRemoved == 0 {
		e.mark(oldID, dirtyPaint)
	}
	if mID != 0 {
		e.mark(mID, dirtyPaint)
	}
	if oldID != mID {
		if oldID != 0 && int(oldID) < len(e.nodes) && e.n(oldID).flags&flagRemoved == 0 {
			if b := e.ext[oldID].bars; b != nil && b.markHover != nil {
				fn := b.markHover
				e.handle(func() { fn(-1, Rect{}) })
			}
		}
		if mID != 0 {
			if b := e.ext[mID].bars; b != nil && b.markHover != nil {
				fn, idx, anchor := b.markHover, mIndex, mAnchor
				e.handle(func() { fn(idx, anchor) })
			}
		}
	} else if mID != 0 {
		if b := e.ext[mID].bars; b != nil && b.markHover != nil {
			fn, idx, anchor := b.markHover, mIndex, mAnchor
			e.handle(func() { fn(idx, anchor) })
		}
	}
}

// barPress starts dragging the thumb of the scroll container under p when
// the press is on its bar, or pages toward the press on the bar's track,
// and reports whether it did. Bars that do not show take no press, as
// AppKit's overlay scrollers: it goes to the content under them.
func (e *engine) barPress(p Point) bool {
	_, under := e.hitUnder(p)
	id, axis, g := e.barAt(under, p)
	if id == 0 {
		return false
	}
	e.stopWheel(id)
	p = e.unpose(id, p)
	xe := e.ext[id]
	vertical := axis == 1
	thumb, along, view, content, off := g.h, p.X, g.viewW, g.contentW, g.offX
	if vertical {
		thumb, along, view, content, off = g.v, p.Y, g.viewH, g.contentH, g.offY
	}
	tStart, tLen := thumb.X, thumb.W
	track := g.hTrack.W
	if vertical {
		tStart, tLen, track = thumb.Y, thumb.H, g.vTrack.H
	}
	switch {
	case along >= tStart && along < tStart+tLen:
		e.clearMarkOver()
		e.barDrag = barDrag{id: id, horizontal: !vertical, start: along, from: off,
			travel: max(track-2*g.style.inset()-tLen, 0), reach: content - view}
		if xe.motion != nil && xe.motion.tracks[propScroll] != nil {
			// A scroll on its way stops.
			xe.motion.tracks[propScroll] = nil
		}
	default:
		if conf := xe.bars; conf != nil && len(conf.marks) > 0 {
			at := p.Y
			horizontal := false
			if !vertical {
				at, horizontal = p.X, true
			}
			if idx, _, ok := g.markNear(conf.marks, horizontal, at, 4); ok {
				if conf.markClick != nil {
					fn := conf.markClick
					e.handle(func() { fn(idx) })
				}
				e.mark(id, dirtyPaint)
				return true
			}
		}
		// A page toward the press.
		page := view * 0.9
		if along < tStart {
			page = -page
		}
		dx, dy := page, float32(0)
		if vertical {
			dx, dy = 0, page
		}
		if e.snap == nil || !e.snap.notch(id, dx, dy) {
			e.scrollBar(id, xe, dx, dy)
		}
	}
	e.mark(id, dirtyPaint)
	return true
}

// ownBars is a widget that scrolls what it shows itself and paints its
// own scroll bars, as a text area: its bars take presses and drags as a
// scroll container's.
type ownBars interface {
	// ownBarGeometry returns where its bars are, in its box at box.
	ownBarGeometry(box Rect) scrollGeometry
	// ownBarScroll scrolls it by (dx, dy), as its bars do.
	ownBarScroll(dx, dy float32)
}

// scrollBar scrolls id by (dx, dy), as its bar does: a virtual
// container through its wheel.
func (e *engine) scrollBar(id nodeID, xe *nodeExt, dx, dy float32) {
	if ob, ok := xe.widget.(ownBars); ok {
		ob.ownBarScroll(dx, dy)
		return
	}
	if xe.virt != nil && xe.onScroll != nil {
		fn := xe.onScroll
		e.handle(func() {
			if dx != 0 {
				fn(dx, 0)
			}
			if dy != 0 {
				fn(0, dy)
			}
		})
		return
	}
	e.scrollBy(id, dx, dy)
}

// barOffsets returns how far xe scrolls its content each way, as its bars
// show it: a virtual list's rows, down and sideways, by their own.
func barOffsets(xe *nodeExt) (x, y float32) {
	x, y = xe.scrollX, xe.scrollY
	if xe.virt != nil {
		off, _, _ := xe.virt.bar()
		y = float32(off)
		if sb, ok := xe.virt.(sideBar); ok {
			if off, content, view := sb.barX(); content > view {
				x = float32(off)
			}
		}
	}
	return x, y
}

// dragBar moves the thumb being dragged with the pointer at p.
func (e *engine) dragBar(p Point) {
	d := e.barDrag
	n := e.n(d.id)
	if n.flags&flagRemoved != 0 {
		e.barDrag = barDrag{}
		return
	}
	p = e.unpose(d.id, p)
	xe := e.ext[d.id]
	along := p.Y
	if d.horizontal {
		along = p.X
	}
	if d.travel <= 0 || d.reach <= 0 {
		return
	}
	// A virtual list's content changes size as it measures the rows it
	// comes to, as a text area's its paragraphs: the thumb goes as far
	// through it as along the track.
	now := d.reach
	x, y := barOffsets(xe)
	if ob, ok := xe.widget.(ownBars); ok {
		g := ob.ownBarGeometry(e.absRect(d.id))
		x, y, now = g.offX, g.offY, g.contentH-g.viewH
		if d.horizontal {
			now = g.contentW - g.viewW
		}
	} else if xe.virt != nil {
		if !d.horizontal {
			_, content, view := xe.virt.bar()
			now = float32(content - view)
		} else if sb, ok := xe.virt.(sideBar); ok {
			_, content, view := sb.barX()
			now = float32(content - view)
		}
	}
	to := dragTo(d.from, along-d.start, d.travel, d.reach, now)
	if d.horizontal {
		e.scrollBar(d.id, xe, to-x, 0)
		return
	}
	e.scrollBar(d.id, xe, 0, to-y)
}

// dragTo returns the offset of content whose thumb moved by moved DIPs
// along a track with travel DIPs of room since the offset was from, the
// content scrolling as far as reach when the drag started and as far as
// now: the thumb goes as far through the content as along the track, and
// the end of the track shows the end.
func dragTo(from, moved, travel, reach, now float32) float32 {
	if reach <= 0 || now <= 0 {
		return 0
	}
	return max(0, min(from/reach+moved/travel, 1)) * now
}

// endBarDrag ends a drag of id's thumb, if one is on its way.
func (e *engine) endBarDrag(id nodeID) {
	if e.barDrag.id == id && id != 0 {
		e.barDrag = barDrag{}
		e.mark(id, dirtyPaint)
		if e.snap != nil {
			// Let go, it rests at the nearest place.
			e.snap.scrolled(id)
		}
	}
}

// overflowing reports whether id is a scroll container with somewhere to
// scroll, whose bars show while the pointer is over it.
func (e *engine) overflowing(id nodeID) bool {
	xe := e.ext[id]
	if xe == nil || e.touch != nil && e.lastTouch {
		return false
	}
	if xe.virt != nil {
		return true
	}
	n := e.n(id)
	sx, sy := e.style(id).scrolls()
	return sx && xe.contentW > n.w+0.5 || sy && xe.contentH > n.h+0.5
}

// barsHover paints id anew as the pointer enters or leaves it, if it is a
// scroll container showing its bars then.
func (e *engine) barsHover(id nodeID) {
	if e.overflowing(id) {
		e.mark(id, dirtyPaint)
	}
}
