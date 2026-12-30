// Command 7dtd-stats shows live statistics from 7 Days to Die log files.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

const (
	minWidth     = 80
	minHeight    = 24
	pollInterval = 500 * time.Millisecond
	recentWindow = 30 * time.Second
)

type tickMsg time.Time

type model struct {
	dir    string
	tailer *Tailer
	stats  *Stats
	width  int
	height int
	err    string
}

func newModel(dir string) *model {
	m := &model{dir: dir, stats: NewStats()}
	m.poll()
	return m
}

// poll switches to a newer log file if the game restarted, then reads new lines.
func (m *model) poll() {
	newest := NewestLog(m.dir)
	if newest == "" {
		m.tailer, m.stats = nil, NewStats()
		return
	}
	if m.tailer == nil || m.tailer.Path != newest {
		m.tailer, m.stats = &Tailer{Path: newest}, NewStats()
	}
	lines, err := m.tailer.ReadNew()
	if err != nil {
		m.err = err.Error()
		return
	}
	m.err = ""
	for _, l := range lines {
		m.stats.AddLine(l)
	}
}

func tick() tea.Cmd {
	return tea.Tick(pollInterval, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *model) Init() tea.Cmd { return tick() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		m.poll()
		return m, tick()
	}
	return m, nil
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("10"))
	headStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	noteStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("11"))
	barStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	wrnStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	borderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

// fit truncates or pads s to exactly w display cells.
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return runewidth.FillRight(runewidth.Truncate(s, w, "…"), w)
}

func (m *model) View() string {
	w, h := m.width, m.height
	if w == 0 {
		return ""
	}
	if w < minWidth || h < minHeight {
		msg := fmt.Sprintf("Please enlarge the window (at least %dx%d, currently %dx%d)", minWidth, minHeight, w, h)
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, msg)
	}
	return Render(m.stats, m.tailer, m.dir, m.err, w, h, time.Now())
}

// Render draws the whole screen. It is separate from the model so it can be
// tested and used for the --summary output.
func Render(s *Stats, t *Tailer, dir, errMsg string, outerW, outerH int, now time.Time) string {
	// Everything inside the outer box is laid out in w x h cells. Borders take
	// two columns, and two rows plus three separator rows.
	w, h := outerW-2, outerH-5
	var out []string

	// Row 0: title and active zombie count.
	active := "--"
	if n := len(s.Status); n > 0 {
		p := s.Status[n-1]
		active = fmt.Sprintf("%d (as of %s)", p.Zombies, p.Time.Format("15:04:05"))
	}
	title := titleStyle.Render("7 Days to Die Stats")
	right := "Active zombies: " + headStyle.Render(active)
	gap := w - lipgloss.Width(title) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	out = append(out, title+strings.Repeat(" ", gap)+right)

	// Row 1: file info or "no data" note.
	switch {
	case errMsg != "":
		out = append(out, errStyle.Render(fit("Error reading log: "+errMsg, w)))
	case t == nil:
		out = append(out, noteStyle.Render(fit(" No data: no log files found in "+dir, w)))
	case !s.HasData():
		out = append(out, noteStyle.Render(fit(" No data yet in "+filepath.Base(t.Path), w)))
	default:
		info := "Log: " + filepath.Base(t.Path)
		if !s.LastLine.IsZero() {
			info += "   Last entry: " + s.LastLine.Format("2006-01-02 15:04:05")
		}
		out = append(out, dimStyle.Render(fit(info, w)))
	}

	// Split the remaining rows between tables, chart and messages.
	rest := h - 2
	tableH := max(6, rest*40/100)
	chartH := max(6, (rest-tableH)*55/100)
	msgH := rest - tableH - chartH

	// Three table columns separated by vertical bars; the last takes any
	// leftover width so the row fills the box exactly.
	colW := (w - 2) / 3
	lastW := w - 2 - 2*colW
	tables := [][]string{
		table("Zombie kills", "Kills", s.ZombieKills, colW, tableH),
		table("Player deaths", "Deaths", s.Deaths, colW, tableH),
		table("Animal kills", "Kills", s.AnimalKills, lastW, tableH),
	}
	bar := borderStyle.Render("│")
	var tableRows []string
	for i := 0; i < tableH; i++ {
		tableRows = append(tableRows, tables[0][i]+bar+tables[1][i]+bar+tables[2][i])
	}

	line := func(n int) string { return strings.Repeat("─", n) }
	edge := func(l, mid, r string) string {
		return borderStyle.Render(l + mid + r)
	}
	cols := func(j string) string { return line(colW) + j + line(colW) + j + line(lastW) }

	var screen []string
	screen = append(screen, edge("┌", line(w), "┐"))
	for _, l := range out {
		screen = append(screen, bar+l+bar)
	}
	screen = append(screen, edge("├", cols("┬"), "┤"))
	for _, l := range tableRows {
		screen = append(screen, bar+l+bar)
	}
	screen = append(screen, edge("├", cols("┴"), "┤"))
	for _, l := range chart(s, w, chartH) {
		screen = append(screen, bar+l+bar)
	}
	screen = append(screen, edge("├", line(w), "┤"))
	for _, l := range messages(s, now, w, msgH) {
		screen = append(screen, bar+l+bar)
	}
	screen = append(screen, edge("└", line(w), "┘"))
	return strings.Join(screen, "\n")
}

func table(title, unit string, counts map[string]int, w, h int) []string {
	type row struct {
		name string
		n    int
	}
	var rows []row
	total := 0
	for k, v := range counts {
		rows = append(rows, row{k, v})
		total += v
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].n != rows[j].n {
			return rows[i].n > rows[j].n
		}
		return rows[i].name < rows[j].name
	})

	numW := 7
	nameW := w - numW - 1
	lines := []string{
		titleStyle.Render(fit(fmt.Sprintf("%s (%d)", title, total), w)),
		headStyle.Render(fit("Player", nameW) + " " + fmt.Sprintf("%*s", numW, unit)),
	}
	space := h - 2
	for i, r := range rows {
		if len(lines)-2 == space-1 && len(rows)-i > 1 {
			lines = append(lines, dimStyle.Render(fit(fmt.Sprintf("… %d more", len(rows)-i), w)))
			break
		}
		lines = append(lines, fit(r.name, nameW)+" "+fmt.Sprintf("%*d", numW, r.n))
	}
	if len(rows) == 0 {
		lines = append(lines, dimStyle.Render(fit("(none)", w)))
	}
	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	return lines
}

var blocks = []rune(" ▁▂▃▄▅▆▇█")

func chart(s *Stats, w, h int) []string {
	plotRows := h - 2 // title + time axis
	labelW := 4
	plotW := w - labelW - 1

	// Downsample to the plot width, keeping the maximum per column so that
	// spikes are not lost over a long session.
	vals := make([]int, 0, plotW)
	n := len(s.Status)
	if n <= plotW {
		for _, p := range s.Status {
			vals = append(vals, p.Zombies)
		}
	} else {
		for c := 0; c < plotW; c++ {
			a, b := c*n/plotW, (c+1)*n/plotW
			mx := 0
			for _, p := range s.Status[a:b] {
				mx = max(mx, p.Zombies)
			}
			vals = append(vals, mx)
		}
	}
	yMax := s.MaxSpawned
	for _, v := range vals {
		yMax = max(yMax, v)
	}
	if yMax == 0 {
		yMax = 1
	}

	label := "Active zombies over session"
	if s.MaxSpawned > 0 {
		label += fmt.Sprintf(" (max spawned %d)", s.MaxSpawned)
	}
	lines := []string{titleStyle.Render(fit(label, w))}
	for r := plotRows - 1; r >= 0; r-- {
		var sb strings.Builder
		for _, v := range vals {
			eighths := v * plotRows * 8 / yMax
			if v > 0 && eighths == 0 {
				eighths = 1 // make non-zero values visible
			}
			cell := eighths - r*8
			switch {
			case cell >= 8:
				sb.WriteRune(blocks[8])
			case cell > 0:
				sb.WriteRune(blocks[cell])
			default:
				sb.WriteRune(' ')
			}
		}
		yl := "    "
		if r == plotRows-1 {
			yl = fmt.Sprintf("%4d", yMax)
		} else if r == 0 {
			yl = fmt.Sprintf("%4d", 0)
		}
		lines = append(lines, dimStyle.Render(yl)+"│"+barStyle.Render(fit(sb.String(), plotW)))
	}
	axis := strings.Repeat(" ", labelW) + "└"
	if n > 0 {
		start := s.Status[0].Time.Format("15:04")
		end := s.Status[n-1].Time.Format("15:04")
		used := min(len(vals), plotW)
		pad := max(1, used-len(start)-len(end))
		axis += start + strings.Repeat(" ", pad) + end
	} else {
		axis += "(no status lines yet)"
	}
	lines = append(lines, dimStyle.Render(fit(axis, w)))
	return lines
}

func messages(s *Stats, now time.Time, w, h int) []string {
	recent := s.RecentMessages(now, recentWindow)
	lines := []string{titleStyle.Render(fit(fmt.Sprintf("Warnings and errors (last 30 seconds): %d", len(recent)), w))}

	// Collapse repeated identical messages.
	type entry struct {
		m     LogMessage
		count int
	}
	var entries []entry
	index := map[string]int{}
	for _, m := range recent {
		key := m.Level + m.Text
		if i, ok := index[key]; ok {
			entries[i].count++
			continue
		}
		index[key] = len(entries)
		entries = append(entries, entry{m, 1})
	}
	for _, e := range entries {
		if len(lines) == h {
			break
		}
		text := e.m.Time.Format("15:04:05") + " " + e.m.Level + " " + e.m.Text
		if e.count > 1 {
			text += fmt.Sprintf(" (x%d)", e.count)
		}
		st := wrnStyle
		if e.m.Level == "ERR" {
			st = errStyle
		}
		lines = append(lines, st.Render(fit(text, w)))
	}
	if len(entries) == 0 {
		lines = append(lines, dimStyle.Render(fit("(none)", w)))
	}
	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	return lines[:h]
}

func main() {
	dir := flag.String("dir", LogDir(), "folder containing 7 Days to Die log files")
	summary := flag.Bool("summary", false, "print the current screen once and exit (for testing)")
	flag.Parse()

	m := newModel(*dir)
	if *summary {
		fmt.Println(Render(m.stats, m.tailer, m.dir, m.err, 120, 30, time.Now()))
		return
	}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
