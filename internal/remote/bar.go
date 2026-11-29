package remote

import "github.com/Kyu-seok/hush/internal/adjust"

// BarVolume is the Volume a press or drag at column x on the Volume bar bar
// asks for. The mapping is linear: the leftmost cell is 0 and the rightmost
// is 100, so both ends are reachable, and columns past either end clamp. The
// row doesn't matter: the bar is the same at every row.
//
// A bar one cell wide has no room between its ends; that cell is 100.
func BarVolume(bar Rect, x int) int {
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
