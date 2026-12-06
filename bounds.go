package divisionsmatch

import "slices"

func (rb *Rulebook) withBounds(res DivisionResult, d Division, groups map[string][]indexed) DivisionResult {
	running := rb.runningOf(d, groups)
	for i := range res.Matches {
		m := &res.Matches[i]
		m.HomeBest, m.HomeWorst = m.HomeScore, m.HomeScore
		m.AwayBest, m.AwayWorst = m.AwayScore, m.AwayScore
	}
	for i := range res.Standing {
		res.Standing[i].Running = running[res.Standing[i].Club]
	}
	if len(running) > 0 {
		for _, club := range d.Clubs {
			best := rb.newDivision(d, bestCase(groups, d, club))
			for i := range res.Matches {
				m, b := &res.Matches[i], best.Matches[i]
				switch club {
				case m.Home:
					m.HomeBest, m.AwayWorst = b.HomeScore, b.AwayScore
				case m.Away:
					m.AwayBest, m.HomeWorst = b.AwayScore, b.HomeScore
				}
			}
		}
	}
	for i := range res.Matches {
		m := &res.Matches[i]
		hb, ab := rb.matchPoints(Match{
			HomeAbsent: m.HomeAbsent, AwayAbsent: m.AwayAbsent, HomeScore: m.HomeBest, AwayScore: m.AwayWorst,
		})
		hw, aw := rb.matchPoints(Match{
			HomeAbsent: m.HomeAbsent, AwayAbsent: m.AwayAbsent, HomeScore: m.HomeWorst, AwayScore: m.AwayBest,
		})
		m.Decided = hb == hw && ab == aw
	}
	return res
}

func (rb *Rulebook) runningOf(d Division, groups map[string][]indexed) map[string]int {
	out := map[string]int{}
	for _, rg := range rb.Groups {
		for _, r := range groups[rg.Name] {
			if r.Status == StatusRunning && slices.Contains(d.Clubs, r.Club) && !slices.Contains(d.Absent, r.Club) {
				out[r.Club]++
			}
		}
	}
	return out
}

func bestCase(groups map[string][]indexed, d Division, club string) map[string][]indexed {
	out := make(map[string][]indexed, len(groups))
	ahead := 0
	for g, runners := range groups {
		rows := slices.Clone(runners)
		for i := range rows {
			r := &rows[i]
			if r.Status != StatusRunning || !slices.Contains(d.Clubs, r.Club) {
				continue
			}
			if r.Club == club {
				ahead++
				r.Status, r.Time = StatusOK, ahead
			} else {
				r.Status, r.Time = StatusDNF, 0
			}
		}
		out[g] = rows
	}
	return out
}
