package server

import "github.com/ogudf/guilan/protocol"

// maxExperience is the most a player accumulates.
const maxExperience = 1<<31 - 1

// Experience is the total of experience points and the level they make.
func (p *Player) Experience() (total, level int) {
	level, _ = levelOf(p.xp)
	return p.xp, level
}

// AddExperience gives (or with n < 0 takes) points and shows the bar. A game
// that sends its own SetExperience should not use it.
func (p *Player) AddExperience(n int) {
	p.xp = max(0, min(maxExperience, p.xp+max(-maxExperience, min(maxExperience, n))))
	p.sendExperience()
}

func (p *Player) sendExperience() {
	level, bar := levelOf(p.xp)
	p.Send(&protocol.SetExperience{Bar: bar, Level: int32(level), Total: int32(p.xp)})
}

// levelOf is vanilla's level for a total of points and how far into the next.
func levelOf(total int) (level int, bar float32) {
	for {
		need := 9*level - 158
		switch {
		case level < 16:
			need = 2*level + 7
		case level < 31:
			need = 5*level - 38
		}
		if total < need {
			return level, float32(total) / float32(need)
		}
		total -= need
		level++
	}
}
