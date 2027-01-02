package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Braille cells are 2 dots wide and 4 dots tall; brailleBits maps a dot at
// (column, row) inside a cell to its bit in the U+2800 block.
var brailleBits = [2][4]rune{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

// chartScale returns the vertical bounds shared by both series, padded when
// the series are flat so a constant line sits mid-chart.
func chartScale(series ...[]float64) (lo, hi float64) {
	first := true
	for _, s := range series {
		for _, v := range s {
			if first || v < lo {
				lo = v
			}
			if first || v > hi {
				hi = v
			}
			first = false
		}
	}
	if hi-lo < 1e-9 {
		lo, hi = lo-1, hi+1
	}
	return lo, hi
}

// plotSeries draws series onto a dot grid, one sample per dot column, and
// joins neighbouring samples with a vertical run so the line stays unbroken.
func plotSeries(series []float64, lo, hi float64, dotsWide, dotsTall int) [][]bool {
	grid := make([][]bool, dotsTall)
	for y := range grid {
		grid[y] = make([]bool, dotsWide)
	}
	rowOf := func(v float64) int {
		y := int((hi - v) / (hi - lo) * float64(dotsTall-1))
		return min(max(y, 0), dotsTall-1)
	}
	prev := -1
	for x := 0; x < dotsWide && x < len(series); x++ {
		y := rowOf(series[x])
		from, to := y, y
		if prev >= 0 {
			from, to = min(prev, y), max(prev, y)
		}
		for row := from; row <= to; row++ {
			grid[row][x] = true
		}
		prev = y
	}
	return grid
}

// renderGrowthChart draws value and contributions as two braille lines in a
// width x height cell area. Both series are sampled at 2*width points. Value
// is drawn in the accent ink and wins cells it shares with contributions.
func renderGrowthChart(values, contributed []float64, width, height int) []string {
	lo, hi := chartScale(values, contributed)
	dotsWide, dotsTall := width*2, height*4
	valueGrid := plotSeries(values, lo, hi, dotsWide, dotsTall)
	contribGrid := plotSeries(contributed, lo, hi, dotsWide, dotsTall)

	lines := make([]string, height)
	for row := range height {
		var line strings.Builder
		var run strings.Builder
		runStyle := -1
		flush := func() {
			if run.Len() == 0 {
				return
			}
			switch runStyle {
			case 1:
				line.WriteString(accentStyle.Render(run.String()))
			case 2:
				line.WriteString(mutedStyle.Render(run.String()))
			default:
				line.WriteString(run.String())
			}
			run.Reset()
		}
		for col := range width {
			var valueBits, contribBits rune
			for dx := range 2 {
				for dy := range 4 {
					x, y := col*2+dx, row*4+dy
					if valueGrid[y][x] {
						valueBits |= brailleBits[dx][dy]
					}
					if contribGrid[y][x] {
						contribBits |= brailleBits[dx][dy]
					}
				}
			}
			cell, style := ' ', 0
			switch {
			case valueBits != 0:
				cell, style = 0x2800|valueBits|contribBits, 1
			case contribBits != 0:
				cell, style = 0x2800|contribBits, 2
			}
			if style != runStyle {
				flush()
				runStyle = style
			}
			run.WriteRune(cell)
		}
		flush()
		lines[row] = lipgloss.NewStyle().Width(width).Render(line.String())
	}
	return lines
}

// sparkline draws values as a one-row braille line, width cells wide, with
// values sampled at 2*width points.
func sparkline(values []float64, width int) string {
	lo, hi := chartScale(values)
	grid := plotSeries(values, lo, hi, width*2, 4)
	var line strings.Builder
	for col := range width {
		var bits rune
		for dx := range 2 {
			for dy := range 4 {
				if grid[dy][col*2+dx] {
					bits |= brailleBits[dx][dy]
				}
			}
		}
		if bits == 0 {
			line.WriteRune(' ')
			continue
		}
		line.WriteRune(0x2800 | bits)
	}
	return line.String()
}
