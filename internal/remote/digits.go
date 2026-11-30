package remote

import (
	"strconv"
	"strings"

	"github.com/Kyu-seok/hush/internal/adjust"
)

// digitHeight is how many rows a large digit takes.
const digitHeight = 5

// digitWidth is how many columns a large digit takes; one blank column
// separates neighbouring digits.
const digitWidth = 3

// digits are the large digits 0–9, drawn with full blocks so they stay
// single-width in every terminal.
var digits = [10][digitHeight]string{
	{"███", "█ █", "█ █", "█ █", "███"},
	{" █ ", "██ ", " █ ", " █ ", "███"},
	{"███", "  █", "███", "█  ", "███"},
	{"███", "  █", "███", "  █", "███"},
	{"█ █", "█ █", "███", "  █", "  █"},
	{"███", "█  ", "███", "  █", "███"},
	{"███", "█  ", "███", "█ █", "███"},
	{"███", "  █", "  █", "  █", "  █"},
	{"███", "█ █", "███", "█ █", "███"},
	{"███", "█ █", "███", "  █", "███"},
}

func bigNumberWidth(volume int) int {
	n := len(strconv.Itoa(adjust.Clamp(volume)))
	return n*digitWidth + n - 1
}

// bigNumber draws a Volume as large digits, digitHeight rows tall.
func bigNumber(volume int) string {
	text := strconv.Itoa(adjust.Clamp(volume))
	rows := make([]string, digitHeight)
	for y := range rows {
		parts := make([]string, len(text))
		for i, ch := range text {
			parts[i] = digits[ch-'0'][y]
		}
		rows[y] = strings.Join(parts, " ")
	}
	return strings.Join(rows, "\n")
}
