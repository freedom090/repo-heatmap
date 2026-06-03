package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

var colors = [5]string{
	"#ebedf0", // 0 commits
	"#9be9a8", // low
	"#40c463", // medium
	"#30a14e", // high
	"#216e39", // highest
}

const (
	cellSize = 11
	cellGap  = 2
	step     = cellSize + cellGap
)

func main() {
	months := flag.Int("months", 12, "number of months to show")
	output := flag.String("output", "", "output file (default stdout)")
	flag.Parse()

	end := time.Now().Truncate(24 * time.Hour)
	start := end.AddDate(0, -(*months), 0)
	start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, start.Location())

	counts, err := collectCommits(start, end)
	if err != nil {
		fmt.Fprintf(os.Stderr, "repo-heatmap: %v\n", err)
		os.Exit(1)
	}

	var w io.Writer = os.Stdout
	if *output != "" {
		f, err := os.Create(*output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "repo-heatmap: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	renderSVG(w, counts, start, end)
}

func collectCommits(since, until time.Time) (map[string]int, error) {
	cmd := exec.Command("git",
		"log", "--format=%ad", "--date=short",
		fmt.Sprintf("--since=%s", since.Format("2006-01-02")),
		fmt.Sprintf("--until=%s", until.Format("2006-01-02")),
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	counts := make(map[string]int)
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			counts[line]++
		}
	}
	return counts, nil
}

func renderSVG(w io.Writer, counts map[string]int, start, end time.Time) {
	// Align to week start (Sunday) and end (Saturday)
	weekStart := start
	for weekStart.Weekday() != time.Sunday {
		weekStart = weekStart.AddDate(0, 0, -1)
	}
	weekEnd := end
	for weekEnd.Weekday() != time.Saturday {
		weekEnd = weekEnd.AddDate(0, 0, 1)
	}

	days := int(weekEnd.Sub(weekStart).Hours()/24) + 1
	cols := days / 7

	// Build grid [col][row]
	grid := make([][]int, cols)
	for i := range grid {
		grid[i] = make([]int, 7)
	}
	d := weekStart
	for col := 0; col < cols; col++ {
		for row := 0; row < 7; row++ {
			key := d.Format("2006-01-02")
			grid[col][row] = counts[key]
			d = d.AddDate(0, 0, 1)
		}
	}

	// Find max for level calculation
	maxCount := 0
	for _, row := range grid {
		for _, c := range row {
			if c > maxCount {
				maxCount = c
			}
		}
	}

	// Collect month label positions
	type monthLabel struct {
		col  int
		name string
	}
	var months []monthLabel
	lastMonth := ""
	d = weekStart
	for col := 0; col < cols; col++ {
		// Check all 7 days in this column for month boundaries
		for row := 0; row < 7; row++ {
			m := d.Format("01")
			if m != lastMonth {
				months = append(months, monthLabel{col, d.Format("Jan")})
				lastMonth = m
			}
			d = d.AddDate(0, 0, 1)
		}
	}

	// SVG dimensions
	width := cols*step - cellGap + 40
	height := 7*step - cellGap + 30
	gridLeft := 30
	gridTop := 20

	totalW := gridLeft + width + 10
	totalH := gridTop + height + 25

	// Render SVG
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" font-family="monospace">`+"\n", totalW, totalH)

	// Day labels (Mon, Wed, Fri)
	dayNames := []string{"", "Mon", "", "Wed", "", "Fri", ""}
	for row := 0; row < 7; row++ {
		if dayNames[row] == "" {
			continue
		}
		y := gridTop + row*step + cellSize - 2
		fmt.Fprintf(w, `<text x="%d" y="%d" font-size="10" fill="#666" text-anchor="end">%s</text>`+"\n",
			gridLeft-5, y, dayNames[row])
	}

	// Month labels
	for _, ml := range months {
		x := gridLeft + ml.col*step + cellSize/2
		fmt.Fprintf(w, `<text x="%d" y="%d" font-size="10" fill="#666" text-anchor="start">%s</text>`+"\n",
			x, gridTop-5, ml.name)
	}

	// Heatmap cells
	for col := 0; col < cols; col++ {
		for row := 0; row < 7; row++ {
			x := gridLeft + col*step
			y := gridTop + row*step
			lvl := level(grid[col][row], maxCount)
			fill := colors[lvl]
			fmt.Fprintf(w, `<rect x="%d" y="%d" width="%d" height="%d" rx="2" fill="%s"/>`+"\n",
				x, y, cellSize, cellSize, fill)
		}
	}

	// Legend
	legendX := gridLeft + cols*step - 180
	if legendX < gridLeft {
		legendX = gridLeft
	}
	legendY := gridTop + height + 5
	fmt.Fprintf(w, `<text x="%d" y="%d" font-size="10" fill="#666">Less</text>`+"\n", legendX-30, legendY+9)
	for i := 0; i < 5; i++ {
		x := legendX + i*step
		fmt.Fprintf(w, `<rect x="%d" y="%d" width="%d" height="%d" rx="2" fill="%s"/>`+"\n",
			x, legendY, cellSize, cellSize, colors[i])
	}
	fmt.Fprintf(w, `<text x="%d" y="%d" font-size="10" fill="#666">More</text>`+"\n",
		legendX+5*step+5, legendY+9)

	fmt.Fprintf(w, "</svg>\n")
}

func level(count, max int) int {
	if count == 0 {
		return 0
	}
	if max <= 4 {
		return count
	}
	// Quantile-based levels
	ratio := float64(count) / float64(max)
	switch {
	case ratio <= 0.25:
		return 1
	case ratio <= 0.50:
		return 2
	case ratio <= 0.75:
		return 3
	default:
		return 4
	}
}
