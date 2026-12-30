package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// StatusPoint is one periodic "Time: ... Zom: N" status line from the log.
type StatusPoint struct {
	Time    time.Time
	Zombies int
	Players int
}

// LogMessage is a warning or error line from the log.
type LogMessage struct {
	Time  time.Time
	Level string
	Text  string
}

// Stats holds everything collected for the current session (one log file).
type Stats struct {
	ZombieKills map[string]int
	AnimalKills map[string]int
	Deaths      map[string]int
	Status      []StatusPoint
	Messages    []LogMessage
	MaxSpawned  int
	LastLine    time.Time
	Lines       int
}

func NewStats() *Stats {
	return &Stats{
		ZombieKills: map[string]int{},
		AnimalKills: map[string]int{},
		Deaths:      map[string]int{},
	}
}

var (
	reLine       = regexp.MustCompile(`^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d) \S+ (INF|WRN|ERR|EXC) (.*)$`)
	reKill       = regexp.MustCompile(`^Entity (.+?) \d+ killed by (.+?) \d+$`)
	reDeath      = regexp.MustCompile(`^GMSG: Player '(.+)' died$`)
	reStatus     = regexp.MustCompile(`^Time: .*? Ply: (\d+) Zom: (\d+) `)
	reMaxSpawned = regexp.MustCompile(`^GamePref\.MaxSpawnedZombies = (\d+)`)
)

// IsZombie reports whether an entity name is a zombie. Names such as
// "animalZombieDog" count as zombies.
func IsZombie(entity string) bool {
	return strings.Contains(strings.ToLower(entity), "zombie")
}

// IsAnimal reports whether an entity name is a non-zombie animal.
func IsAnimal(entity string) bool {
	return strings.HasPrefix(strings.ToLower(entity), "animal") && !IsZombie(entity)
}

// IsPlayer reports whether a killer name looks like a player rather than a
// zombie or animal (zombies and animals can also kill things).
func IsPlayer(name string) bool {
	l := strings.ToLower(name)
	return !strings.HasPrefix(l, "zombie") && !strings.HasPrefix(l, "animal")
}

// AddLine parses one log line and updates the statistics.
func (s *Stats) AddLine(line string) {
	line = strings.TrimRight(line, "\r\n")
	s.Lines++

	m := reLine.FindStringSubmatch(line)
	if m == nil {
		if mm := reMaxSpawned.FindStringSubmatch(line); mm != nil {
			s.MaxSpawned, _ = strconv.Atoi(mm[1])
		}
		return
	}
	t, err := time.ParseInLocation("2006-01-02T15:04:05", m[1], time.Local)
	if err != nil {
		return
	}
	s.LastLine = t
	level, msg := m[2], m[3]

	switch level {
	case "WRN", "ERR", "EXC":
		lv := level
		if lv == "EXC" {
			lv = "ERR"
		}
		s.Messages = append(s.Messages, LogMessage{Time: t, Level: lv, Text: msg})
		// Keep memory bounded; only recent messages are shown.
		if len(s.Messages) > 2000 {
			s.Messages = append([]LogMessage(nil), s.Messages[len(s.Messages)-1000:]...)
		}
		return
	}

	if k := reKill.FindStringSubmatch(msg); k != nil {
		victim, killer := k[1], k[2]
		if !IsPlayer(killer) {
			return
		}
		switch {
		case IsZombie(victim):
			s.ZombieKills[killer]++
		case IsAnimal(victim):
			s.AnimalKills[killer]++
		}
		return
	}
	if d := reDeath.FindStringSubmatch(msg); d != nil {
		s.Deaths[d[1]]++
		return
	}
	if st := reStatus.FindStringSubmatch(msg); st != nil {
		ply, _ := strconv.Atoi(st[1])
		zom, _ := strconv.Atoi(st[2])
		s.Status = append(s.Status, StatusPoint{Time: t, Zombies: zom, Players: ply})
	}
}

// HasData reports whether anything displayable has been collected.
func (s *Stats) HasData() bool {
	return len(s.ZombieKills)+len(s.AnimalKills)+len(s.Deaths)+len(s.Status)+len(s.Messages) > 0
}

// RecentMessages returns warnings/errors from the last `window` before now.
func (s *Stats) RecentMessages(now time.Time, window time.Duration) []LogMessage {
	var out []LogMessage
	for i := len(s.Messages) - 1; i >= 0; i-- {
		if now.Sub(s.Messages[i].Time) > window {
			break
		}
		out = append(out, s.Messages[i])
	}
	return out // newest first
}
