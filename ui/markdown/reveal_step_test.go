package markdown

import (
	"strings"
	"testing"
	"time"
)

func TestRevealStepBackwardsClock(t *testing.T) {
	src := strings.Repeat("word ", 3000)
	base := time.Unix(1000, 0)
	rs := &revealState{revealing: true, src: src, last: base}
	r := &Reveal{}
	shown, _ := rs.step(base.Add(16*time.Millisecond), src, true, r, false)
	if shown <= 0 {
		t.Fatalf("shown after first step = %d, want > 0", shown)
	}
	shown2, _ := rs.step(base.Add(-30*time.Millisecond), src, true, r, false)
	if shown2 < shown {
		t.Fatalf("shown went backwards on backwards clock: %d -> %d", shown, shown2)
	}
}

func TestSnapClampsOutOfRangeIndex(t *testing.T) {
	src := strings.Repeat("word ", 100)
	for _, i := range []int{-1749, -1, len(src) + 10} {
		got := snap(src, i, len(src), ByWord)
		if got < 0 || got > len(src) {
			t.Fatalf("snap(src, %d) = %d, want within [0,%d]", i, got, len(src))
		}
	}
}
