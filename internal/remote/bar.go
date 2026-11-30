package remote

import "github.com/Kyu-seok/hush/internal/adjust"

// barVolume is the Volume a press or drag at column x on the Volume bar bar
// asks for. The mapping is linear: the leftmost cell is 0 and the rightmost
// is 100, so both ends are reachable, and columns past either end clamp. The
// row doesn't matter: the bar is the same at every row.
//
// A bar one cell wide has no room between its ends; that cell is 100.
func barVolume(bar Rect, x int) int {
	if bar.W <= 1 {
		if x < bar.X {
			return 0
		}
		return 100
	}
	span := bar.W - 1
	offset := min(max(x-bar.X, 0), span)
	return adjust.Clamp((offset*100 + span/2) / span)
}

// barFill is how many cells of a Volume bar w cells wide are filled at
// volume. It is the inverse of barVolume: the filled cells are the ones whose
// tap asks for no more than volume, so after a tap the fill ends under the
// finger. Volume 0 leaves the bar empty (though a tap on the leftmost cell
// asks for 0) and 100 fills it all; any other Volume fills at least one cell.
func barFill(volume, w int) int {
	if volume <= 0 {
		return 0
	}
	filled := 0
	for x := range w {
		if barVolume(Rect{W: w}, x) <= volume {
			filled++
		}
	}
	return filled
}
