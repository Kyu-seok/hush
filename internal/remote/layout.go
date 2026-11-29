package remote

import (
	"strconv"

	"github.com/Kyu-seok/hush/internal/adjust"
	"github.com/Kyu-seok/hush/internal/audio"
)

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
	variant       Variant
	rects         [numControls]Rect
	disabled      [numControls]bool
}

// Variant is which of the Remote's layouts a terminal size gets.
type Variant int

const (
	// TooSmall shows only the Volume and a "pane too small" hint.
	TooSmall Variant = iota
	// Narrow stacks the controls (phone portrait): device name and [ ✕ ],
	// large Volume number, Volume bar, [ - ] [ + ] side by side, full-width
	// MUTE.
	Narrow
	// Wide puts [ - ], the Volume number and bar, [ + ] and MUTE in one row
	// under the device name and [ ✕ ] (phone landscape, iPad, the Mac).
	Wide
)

func (v Variant) String() string {
	switch v {
	case TooSmall:
		return "TooSmall"
	case Narrow:
		return "Narrow"
	case Wide:
		return "Wide"
	}
	return "Variant(?)"
}

// Variant is which layout this is.
func (l Layout) Variant() Variant { return l.variant }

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

// Thresholds that choose the layout. They come from the terminal size alone
// and are tuned during the device check.
const (
	// wideMinWidth is the narrowest terminal that gets the wide layout. The
	// spec puts narrow under about 50 columns; at 56 the wide row still
	// leaves a Volume bar of at least 10 cells (one cell per 10 Volume).
	wideMinWidth = wideFixedWidth + minWideBarWidth
	// wideMinHeight fits the top row, the 5-row Volume number and the key
	// hint.
	wideMinHeight = wideBodyY + digitHeight + 1
	// narrowMinWidth fits [ - ] and [ + ] side by side, and keeps the
	// three-digit Volume number clear of [ ✕ ].
	narrowMinWidth = 24
	// narrowMinHeight fits the stacked controls and the key hint.
	narrowMinHeight = narrowBodyY + narrowBodyHeight + 1
)

// Sizes the layouts work with.
const (
	muteWidth  = 11 // wide enough for "MUTED" with a space either side, plus the border
	muteHeight = 3
	barMargin  = 2 // empty columns either side of the narrow Volume bar

	stepWidth  = 7 // [ - ] and [ + ]: the label with two spaces either side, plus the border
	quitWidth  = 5 // [ ✕ ]: the label with a space either side, plus the border
	buttonGap  = 2 // empty columns between neighbouring buttons
	buttonRows = 3 // every button: the label row and a border above and below
	margin     = 1 // empty columns at the left and right edges

	// The narrow layout, top to bottom from narrowBodyY: the Volume number,
	// a blank row, the 2-row Volume bar, a blank row, [ - ] [ + ], a blank
	// row, MUTE. The blank rows keep a finger that lands between two targets
	// from hitting either.
	narrowBodyY      = 2 // the number starts beside the bottom of [ ✕ ]
	narrowBarHeight  = 2 // the spec allows 2 rows for the narrow Volume bar
	narrowBodyHeight = digitHeight + 1 + narrowBarHeight + 1 + buttonRows + 1 + muteHeight

	// The wide layout's row, left to right: [ - ], the Volume number in a
	// slot wide enough for 100, the Volume bar, [ + ], MUTE. The number's
	// slot is fixed so the bar doesn't move as the Volume changes.
	wideBodyY       = buttonRows // under [ ✕ ]
	wideBarHeight   = buttonRows // a full-size touch target, like the buttons
	numberSlotWidth = 3*digitWidth + 2
	wideFixedWidth  = margin + stepWidth + buttonGap + numberSlotWidth + buttonGap +
		buttonGap + stepWidth + buttonGap + muteWidth + margin
	minWideBarWidth = 10
	// maxBarWidth is one cell per Volume from 0 to 100: a wider bar would be
	// no finer, so on a very wide terminal the row is centred instead.
	maxBarWidth = 101
)

// tooSmallHint is the hint the too-small view shows under the Volume.
const tooSmallHint = "pane too small"

// Arrange computes the layout for a terminal of width×height cells showing
// state. It is a pure function: the same inputs always give the same layout,
// and which layout (narrow, wide or too small) depends on the size alone.
func Arrange(width, height int, s audio.State) Layout {
	l := Layout{Width: width, Height: height}
	switch {
	case width >= wideMinWidth && height >= wideMinHeight:
		l.arrangeWide(s)
	case width >= narrowMinWidth && height >= narrowMinHeight:
		l.arrangeNarrow(s)
	case width > 0 && height > 0:
		l.arrangeTooSmall(s)
	}
	for c := range numControls {
		l.disabled[c] = !Enabled(c, s)
	}
	return l
}

// arrangeTop places the device name and [ ✕ ] in the top-right corner.
func (l *Layout) arrangeTop() {
	l.rects[QuitButton] = Rect{X: l.Width - margin - quitWidth, Y: 0, W: quitWidth, H: buttonRows}
	// The device name stops a column short of [ ✕ ].
	l.rects[DeviceName] = Rect{X: margin, Y: 0, W: l.Width - 2*margin - 1 - quitWidth, H: 1}
}

// arrangeNarrow stacks the controls; spare rows go above and below them, and
// the key hint stays on the bottom row.
func (l *Layout) arrangeNarrow(s audio.State) {
	l.variant = Narrow
	l.arrangeTop()
	inner := l.Width - 2*margin
	y := narrowBodyY + (l.Height-narrowMinHeight)/2

	if s.VolumeSettable {
		numberW := bigNumberWidth(s.Volume)
		l.rects[VolumeNumber] = Rect{X: centred(l.Width, numberW), Y: y, W: numberW, H: digitHeight}
	} else {
		w := min(len(fixedNotice), inner)
		l.rects[VolumeNumber] = Rect{X: centred(l.Width, w), Y: y + digitHeight/2, W: w, H: 1}
	}
	y += digitHeight + 1

	l.rects[VolumeBar] = Rect{X: barMargin, Y: y, W: l.Width - 2*barMargin, H: narrowBarHeight}
	y += narrowBarHeight + 1

	stepW := (inner - buttonGap) / 2
	l.rects[MinusButton] = Rect{X: margin, Y: y, W: stepW, H: buttonRows}
	l.rects[PlusButton] = Rect{X: l.Width - margin - stepW, Y: y, W: stepW, H: buttonRows}
	y += buttonRows + 1

	l.rects[MuteButton] = Rect{X: margin, Y: y, W: inner, H: muteHeight}

	l.rects[KeyHint] = Rect{X: margin, Y: l.Height - 1, W: inner, H: 1}
}

// arrangeWide puts the controls in one row under the top; spare rows go
// above and below it, and the key hint stays on the bottom row.
func (l *Layout) arrangeWide(s audio.State) {
	l.variant = Wide
	l.arrangeTop()
	y := wideBodyY + (l.Height-wideMinHeight)/2
	rowY := y + (digitHeight-buttonRows)/2 // the buttons and bar sit level with the number's middle

	barW := min(l.Width-wideFixedWidth, maxBarWidth)
	x := margin + (l.Width-wideFixedWidth-barW)/2
	l.rects[MinusButton] = Rect{X: x, Y: rowY, W: stepWidth, H: buttonRows}
	x += stepWidth + buttonGap

	if s.VolumeSettable {
		// The number sits at the right of its slot, next to the bar.
		numberW := bigNumberWidth(s.Volume)
		l.rects[VolumeNumber] = Rect{X: x + numberSlotWidth - numberW, Y: y, W: numberW, H: digitHeight}
	} else {
		// "volume fixed by device" wraps onto three rows of the slot.
		l.rects[VolumeNumber] = Rect{X: x, Y: rowY, W: numberSlotWidth, H: buttonRows}
	}
	x += numberSlotWidth + buttonGap

	l.rects[VolumeBar] = Rect{X: x, Y: rowY, W: barW, H: wideBarHeight}
	x += barW + buttonGap

	l.rects[PlusButton] = Rect{X: x, Y: rowY, W: stepWidth, H: buttonRows}
	x += stepWidth + buttonGap

	l.rects[MuteButton] = Rect{X: x, Y: rowY, W: muteWidth, H: muteHeight}

	l.rects[KeyHint] = Rect{X: margin, Y: l.Height - 1, W: l.Width - 2*margin, H: 1}
}

// arrangeTooSmall centres the Volume as plain text with the hint under it
// (when there is a row for it). There are no buttons: the keys still work.
func (l *Layout) arrangeTooSmall(s audio.State) {
	l.variant = TooSmall
	volumeW := min(len(tooSmallVolumeText(s)), l.Width)
	hintW := min(len(tooSmallHint), l.Width)
	y := max((l.Height-2)/2, 0)
	l.rects[VolumeNumber] = Rect{X: centred(l.Width, volumeW), Y: y, W: volumeW, H: 1}
	if l.Height >= 2 {
		l.rects[KeyHint] = Rect{X: centred(l.Width, hintW), Y: y + 1, W: hintW, H: 1}
	}
}

// tooSmallVolumeText is how the too-small view shows the Volume: plain text,
// or the Fixed-volume notice.
func tooSmallVolumeText(s audio.State) string {
	if !s.VolumeSettable {
		return fixedNotice
	}
	return "Volume " + strconv.Itoa(adjust.Clamp(s.Volume))
}

// centred is the column at which something w wide sits in the middle of a
// terminal width wide (never left of column 0).
func centred(width, w int) int {
	return max((width-w)/2, 0)
}
