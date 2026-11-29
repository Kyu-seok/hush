package remote

import "github.com/Kyu-seok/hush/internal/audio"

// Control is something the Remote draws in its own region of the screen.
type Control int

const (
	// DeviceName is the Output device's name.
	DeviceName Control = iota
	// VolumeNumber is the Volume drawn as large digits.
	VolumeNumber
	// VolumeBar is the Volume bar.
	VolumeBar
	// MuteButton is the MUTE toggle (MUTED, inverted, while Mute is on).
	MuteButton
	// KeyHint is the line listing the keys.
	KeyHint
	// MinusButton is [ - ]: lowers the Volume by one Step.
	MinusButton
	// PlusButton is [ + ]: raises the Volume by one Step.
	PlusButton
	// QuitButton is [ ✕ ]: quits the Remote.
	QuitButton

	numControls
)

func (c Control) String() string {
	switch c {
	case DeviceName:
		return "DeviceName"
	case VolumeNumber:
		return "VolumeNumber"
	case VolumeBar:
		return "VolumeBar"
	case MuteButton:
		return "MuteButton"
	case KeyHint:
		return "KeyHint"
	case MinusButton:
		return "MinusButton"
	case PlusButton:
		return "PlusButton"
	case QuitButton:
		return "QuitButton"
	}
	return "Control(?)"
}

// Rect is a rectangle of terminal cells: columns X to X+W-1 and rows Y to
// Y+H-1, 0-based like Bubble Tea's mouse coordinates.
type Rect struct {
	X, Y, W, H int
}

// Empty reports whether the rectangle has no cells.
func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

// Contains reports whether the cell at column x, row y is inside r.
func (r Rect) Contains(x, y int) bool {
	return !r.Empty() && x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Layout is where each control goes on a terminal of a given size. The view
// is rendered from it, and hit-testing must use the same result, so what you
// see is what you tap.
type Layout struct {
	Width, Height int
	rects         [numControls]Rect
	disabled      [numControls]bool
}

// Rect returns the cells control c occupies. It is empty when the layout has
// no room for c. A rectangle may reach past the terminal's edge, where the
// view clips it.
func (l Layout) Rect(c Control) Rect {
	if c < 0 || c >= numControls {
		return Rect{}
	}
	return l.rects[c]
}

// At returns the control whose region holds the cell at column x, row y, and
// false when the cell is empty space. It uses the same rectangles the view is
// drawn from, so a tap lands on the control that is drawn there.
func (l Layout) At(x, y int) (Control, bool) {
	for c, r := range l.rects {
		if r.Contains(x, y) {
			return Control(c), true
		}
	}
	return 0, false
}

// Sizes the layout works with.
const (
	muteWidth  = 11 // wide enough for "MUTED" with a space either side, plus the border
	muteHeight = 3
	barHeight  = 2
	barMargin  = 2 // empty columns either side of the Volume bar

	stepWidth  = 7 // [ - ] and [ + ]: the label with two spaces either side, plus the border
	quitWidth  = 5 // [ ✕ ]: the label with a space either side, plus the border
	buttonGap  = 2 // empty columns between neighbouring buttons
	buttonRows = 3 // every button: the label row and a border above and below
)

// Arrange computes the layout for a terminal of width×height cells showing
// state. It is a pure function: the same inputs always give the same layout.
//
// This is the single layout of the first Remote: device name (with [ ✕ ] in
// the top-right corner), large Volume number, Volume bar, the row
// [ - ] MUTE [ + ] and the key hint, stacked from the top.
func Arrange(width, height int, s audio.State) Layout {
	l := Layout{Width: width, Height: height}
	if width <= 0 || height <= 0 {
		return l
	}
	l.rects[QuitButton] = Rect{X: max(width-1-quitWidth, 0), Y: 0, W: quitWidth, H: buttonRows}
	// The device name stops a column short of [ ✕ ].
	l.rects[DeviceName] = Rect{X: 1, Y: 0, W: max(width-3-quitWidth, 1), H: 1}

	if s.VolumeSettable {
		numberW := bigNumberWidth(s.Volume)
		l.rects[VolumeNumber] = Rect{X: centred(width, numberW), Y: 2, W: numberW, H: digitHeight}
	} else {
		l.rects[VolumeNumber] = fixedNoticeRect(width)
	}

	l.rects[VolumeBar] = Rect{X: barMargin, Y: 8, W: max(width-2*barMargin, 1), H: barHeight}

	rowX := centred(width, stepWidth+buttonGap+muteWidth+buttonGap+stepWidth)
	l.rects[MinusButton] = Rect{X: rowX, Y: 11, W: stepWidth, H: buttonRows}
	l.rects[MuteButton] = Rect{X: rowX + stepWidth + buttonGap, Y: 11, W: muteWidth, H: muteHeight}
	l.rects[PlusButton] = Rect{X: rowX + stepWidth + buttonGap + muteWidth + buttonGap, Y: 11, W: stepWidth, H: buttonRows}

	l.rects[KeyHint] = Rect{X: 1, Y: 15, W: max(width-2, 1), H: 1}

	for c := range numControls {
		l.disabled[c] = !Enabled(c, s)
	}
	return l
}

// centred is the column at which something w wide sits in the middle of a
// terminal width wide (never left of column 0).
func centred(width, w int) int {
	return max((width-w)/2, 0)
}
