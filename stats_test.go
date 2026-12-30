package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func TestParse(t *testing.T) {
	s := NewStats()
	for _, l := range []string{
		"GamePref.MaxSpawnedZombies = 64",
		"2026-12-18T19:54:56 641.993 INF Entity zombieTomClark 5176 killed by syzygy2112 181",
		"2026-12-18T19:54:57 641.993 INF Entity zombieMarlene 9765 killed by Luke Murphey 171",
		"2026-12-18T19:54:58 641.993 INF Entity animalZombieDog 9766 killed by Luke Murphey 171",
		"2026-12-18T19:54:59 641.993 INF Entity animalChicken 5193 killed by Luke Murphey 171\r",
		"2026-12-18T22:30:13 9958.202 INF GMSG: Player 'boilermaker12' died",
		"2026-12-18T22:30:13 9958.203 INF Entity boilermaker12 171 killed by zombieArlene 12361",
		"2026-12-18T22:30:14 9958.203 INF Entity animalBear 1 killed by zombieFatCop 2",
		"2026-12-18T19:48:14 239.163 INF Time: 3.69m FPS: 59.79 Heap: 2436.9MB Max: 2436.9MB Chunks: 289 CGO: 225 Ply: 2 Zom: 7 Ent: 5 (5) Items: 0 CO: 1 RSS: 5139.1MB",
		"2026-12-18T19:45:00 45.106 ERR [Discord] Disconnected",
		"2026-12-18T19:45:01 45.106 WRN Entity block on pos 1, 2, 3 not found!",
	} {
		s.AddLine(l)
	}
	check := func(name string, got, want int) {
		if got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
	check("max spawned", s.MaxSpawned, 64)
	check("syzygy zombie kills", s.ZombieKills["syzygy2112"], 1)
	check("Luke zombie kills", s.ZombieKills["Luke Murphey"], 2)
	check("Luke animal kills", s.AnimalKills["Luke Murphey"], 1)
	check("zombie killers", len(s.ZombieKills), 2)
	check("animal killers", len(s.AnimalKills), 1)
	check("deaths", s.Deaths["boilermaker12"], 1)
	check("death players", len(s.Deaths), 1)
	check("status points", len(s.Status), 1)
	check("zombies", s.Status[0].Zombies, 7)
	check("messages", len(s.Messages), 2)

	now, _ := time.ParseInLocation("2006-01-02T15:04:05", "2026-12-18T19:45:20", time.Local)
	check("recent messages", len(s.RecentMessages(now, 30*time.Second)), 2)
	now = now.Add(11 * time.Second)
	check("recent after 31s", len(s.RecentMessages(now, 30*time.Second)), 1)
}

func TestTailerPartialLinesAndSharing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "output_log_client__test.txt")
	f, err := os.Create(p) // keep open for writing, like the game does
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tl := &Tailer{Path: p}

	f.WriteString("line one\r\nline tw")
	lines, err := tl.ReadNew()
	if err != nil || len(lines) != 1 || strings.TrimSpace(lines[0]) != "line one" {
		t.Fatalf("got %q, %v", lines, err)
	}
	f.WriteString("o\r\n")
	lines, _ = tl.ReadNew()
	if len(lines) != 1 || strings.TrimSpace(lines[0]) != "line two" {
		t.Fatalf("got %q", lines)
	}
	if _, err := f.WriteString("still writable\n"); err != nil {
		t.Fatal("writer was blocked:", err)
	}
}

func TestRenderSizes(t *testing.T) {
	s := NewStats()
	for _, size := range [][2]int{{80, 24}, {120, 30}, {200, 60}} {
		out := Render(s, nil, "C:\\logs", "", size[0], size[1], time.Now())
		lines := strings.Split(out, "\n")
		if len(lines) != size[1] {
			t.Errorf("%dx%d: %d lines", size[0], size[1], len(lines))
		}
		for i, l := range lines {
			if lw := lipgloss.Width(l); lw != size[0] {
				t.Errorf("%dx%d: line %d is %d wide", size[0], size[1], i, lw)
			}
		}
	}
}
