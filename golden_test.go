package divisionsmatch_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/MetsaApp/iofxml"
	"gopkg.in/yaml.v3"

	dm "github.com/MetsaApp/divisionsmatch"
)

type goldenRace struct {
	Results   string           `yaml:"results"`
	Divisions []goldenDivision `yaml:"divisions"`
}

type goldenDivision struct {
	Name        string           `yaml:"name"`
	Official    string           `yaml:"official"`
	Clubs       []goldenClub     `yaml:"clubs"`
	Standing    []goldenStanding `yaml:"standing"`
	Matches     [][2]float64     `yaml:"matches"`
	Transcribed bool             `yaml:"transcribed"`
	Before      []goldenRound    `yaml:"before"`
}

type goldenRound struct {
	Race     string `yaml:"race"`
	Division string `yaml:"division"`
}

type goldenClub struct {
	Name    string `yaml:"name"`
	Printed string `yaml:"printed"`
}

type goldenStanding struct {
	Club         string  `yaml:"club"`
	ScoreFor     float64 `yaml:"score"`
	ScoreAgainst float64 `yaml:"against"`
	MatchPoints  int     `yaml:"match_points"`
}

func TestGoldenRaces(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*", "race.yml"))
	if err != nil {
		t.Fatal(err)
	}
	must(t, len(files) > 0, "no golden race")
	for _, file := range files {
		t.Run(filepath.Base(filepath.Dir(file)), func(t *testing.T) { testGoldenRace(t, file) })
	}
}

func testGoldenRace(t *testing.T, file string) {
	t.Helper()
	dir := filepath.Dir(file)
	race := readRace(t, file)
	rb := rulebook(t)
	res := computeRace(t, dir, race, rb)
	for i, g := range race.Divisions {
		t.Run(filepath.Base(g.Official), func(t *testing.T) {
			raw, readErr := os.ReadFile(filepath.Join(dir, g.Official))
			if readErr != nil {
				t.Fatal(readErr)
			}
			official := parsePrintout(t, string(raw), g, rb)
			checkTranscription(t, g, official)
			n := checkDivision(t, g, official, res.Divisions[i], rb)
			season := rb.Season(g.Name, append(roundsBefore(t, g, rb), printedNames(res.Divisions[i], g)))
			checkSeason(t, official.season, season)
			t.Logf("%d standing lines, %d matches, %d grid cells, %d runner rows, %d season lines agree",
				len(g.Standing), len(g.Matches), n.cells, n.rows, len(season.Standing))
		})
	}
}

func computeRace(t *testing.T, dir string, race goldenRace, rb *dm.Rulebook) dm.Result {
	t.Helper()
	res := rb.Compute(raceConfig(race), raceRunners(t, dir, race))
	must(t, len(res.Divisions) == len(race.Divisions))
	return res
}

func raceConfig(race goldenRace) dm.Config {
	cfg := dm.Config{}
	for _, g := range race.Divisions {
		d := dm.Division{Name: g.Name}
		for _, c := range g.Clubs {
			d.Clubs = append(d.Clubs, c.Name)
		}
		cfg.Divisions = append(cfg.Divisions, d)
	}
	return cfg
}

func raceRunners(t *testing.T, dir string, race goldenRace) []dm.Runner {
	t.Helper()
	xmlFile, err := os.Open(filepath.Join(dir, race.Results))
	if err != nil {
		t.Fatal(err)
	}
	defer xmlFile.Close()
	doc, err := iofxml.Read(xmlFile)
	if err != nil {
		t.Fatal(err)
	}
	must(t, doc.ResultList != nil, "results is no ResultList: ", doc.Kind)
	return runnersOf(doc.ResultList)
}

func roundsBefore(t *testing.T, g goldenDivision, rb *dm.Rulebook) []dm.DivisionResult {
	t.Helper()
	var out []dm.DivisionResult
	for _, r := range g.Before {
		dir := filepath.Join("testdata", r.Race)
		race := readRace(t, filepath.Join(dir, "race.yml"))
		i := slices.IndexFunc(race.Divisions, func(d goldenDivision) bool { return d.Name == r.Division })
		must(t, i >= 0, "no division ", r.Division, " in ", r.Race)
		out = append(out, printedNames(computeRace(t, dir, race, rb).Divisions[i], race.Divisions[i]))
	}
	return out
}

func printedNames(d dm.DivisionResult, g goldenDivision) dm.DivisionResult {
	names := map[string]string{}
	for _, c := range g.Clubs {
		names[c.Name] = c.Printed
	}
	d.Standing = slices.Clone(d.Standing)
	for i := range d.Standing {
		d.Standing[i].Club = names[d.Standing[i].Club]
	}
	d.Matches = slices.Clone(d.Matches)
	for i := range d.Matches {
		d.Matches[i].Home, d.Matches[i].Away = names[d.Matches[i].Home], names[d.Matches[i].Away]
	}
	d.Groups = slices.Clone(d.Groups)
	for i := range d.Groups {
		rows := slices.Clone(d.Groups[i].Rows)
		for j := range rows {
			if n, ok := names[rows[j].Club]; ok {
				rows[j].Club = n
			}
		}
		d.Groups[i].Rows = rows
	}
	return d
}

func readRace(t *testing.T, file string) goldenRace {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	var race goldenRace
	if err = dec.Decode(&race); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	for i := range race.Divisions {
		for j := range race.Divisions[i].Clubs {
			c := &race.Divisions[i].Clubs[j]
			if c.Printed == "" {
				c.Printed = c.Name
			}
		}
	}
	return race
}

type printout struct {
	standing []goldenStanding
	matches  []printedMatch
	grid     map[string][][2]float64
	ialt     [][2]float64
	rows     []printedRow
	season   []seasonLine
}

type seasonLine struct {
	club    string
	rounds  [][3]float64
	total   [3]float64
	comment string
}

type printedMatch struct {
	home, away string
	score      [2]float64
}

type printedRow struct {
	group, club, class string
	place, time        int
	status             string
	points             []float64
}

var (
	reStandingHeader = regexp.MustCompile(`^\s+score\s+point\s*$`)
	reStanding       = regexp.MustCompile(`^(\S.*?)\s+(\d+(?:\.\d)?)\s+-\s+(\d+(?:\.\d)?)\s+(\d+)\s*$`)
	reMatch          = regexp.MustCompile(`^(\d+) : (.+?)\s+:\s+(\d+(?:\.\d)?)\s+-\s+(\d+(?:\.\d)?)\s*$`)
	reGrid           = regexp.MustCompile(`^(\S+)\s+((?:\d+(?:\.\d)?-\d+(?:\.\d)?\s*)+)$`)
	reCell           = regexp.MustCompile(`(\d+(?:\.\d)?)-(\d+(?:\.\d)?)`)
	reGroupHeader    = regexp.MustCompile(`^(\S+) - \[[\d, ]+\]$`)
	rePlaced         = regexp.MustCompile(`^(\d+)\s+(.*?)\s(\S+)\s+(\d\d):(\d\d):(\d\d)((?:\s+\d+(?:\.\d)?)*)\s*$`)
	reUnplaced       = regexp.MustCompile(`^\s+(.*?)\s+(Fejlst|Ej start|Ej slut|Disk|Maxtid)\s*$`)
	reSeason         = regexp.MustCompile(`^\|\s*\d+\s*\|(.*)\|\s*$`)
	reScorePair      = regexp.MustCompile(`^(\d+(?:\.\d)?)\s*-\s*(\d+(?:\.\d)?)$`)
	reThisRound      = regexp.MustCompile(`^Divisionsmatch \(`)
)

func parsePrintout(t *testing.T, text string, g goldenDivision, rb *dm.Rulebook) printout {
	t.Helper()
	p := printout{grid: map[string][][2]float64{}}
	inStanding, group, thisRound := false, "", false
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimLeft(line, "\f")
		switch {
		case reThisRound.MatchString(line):
			thisRound = true
		case !thisRound && reSeason.MatchString(line):
			p.season = append(p.season, parseSeasonLine(t, reSeason.FindStringSubmatch(line)[1]))
		case !thisRound:
		case reStandingHeader.MatchString(line):
			inStanding = true
		case inStanding && strings.TrimSpace(line) == "":
			inStanding = false
		case inStanding:
			m := reStanding.FindStringSubmatch(line)
			must(t, m != nil, "standing line: ", line)
			p.standing = append(p.standing, goldenStanding{
				Club: clubByPrinted(t, g, m[1]), ScoreFor: num(t, m[2]), ScoreAgainst: num(t, m[3]),
				MatchPoints: int(num(t, m[4])),
			})
		case reMatch.MatchString(line):
			m := reMatch.FindStringSubmatch(line)
			home, away := matchClubs(t, g, m[2])
			p.matches = append(p.matches, printedMatch{home, away, [2]float64{num(t, m[3]), num(t, m[4])}})
		case reGroupHeader.MatchString(line):
			group = reGroupHeader.FindStringSubmatch(line)[1]
		case reGrid.MatchString(line):
			m := reGrid.FindStringSubmatch(line)
			var cells [][2]float64
			for _, c := range reCell.FindAllStringSubmatch(m[2], -1) {
				cells = append(cells, [2]float64{num(t, c[1]), num(t, c[2])})
			}
			if m[1] == "Ialt:" {
				p.ialt = cells
			} else if _, ok := rb.Group(m[1]); ok {
				p.grid[m[1]] = cells
			}
		case group != "" && rePlaced.MatchString(line):
			m := rePlaced.FindStringSubmatch(line)
			row := printedRow{
				group: group, club: clubInRow(t, g, m[2]), class: m[3], place: int(num(t, m[1])),
				time: int(num(t, m[4])*3600 + num(t, m[5])*60 + num(t, m[6])),
			}
			for tok := range strings.FieldsSeq(m[7]) {
				row.points = append(row.points, num(t, tok))
			}
			p.rows = append(p.rows, row)
		case group != "" && reUnplaced.MatchString(line):
			m := reUnplaced.FindStringSubmatch(line)
			p.rows = append(p.rows, printedRow{group: group, club: clubInRow(t, g, m[1]), status: m[2]})
		}
	}
	return p
}

func parseSeasonLine(t *testing.T, cells string) seasonLine {
	t.Helper()
	parts := strings.Split(cells, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	must(t, len(parts) >= 6 && len(parts)%2 == 0, "season row: ", cells)
	line := seasonLine{club: parts[0], comment: parts[len(parts)-1]}
	var pairs [][3]float64
	for i := 1; i+1 < len(parts); i += 2 {
		m := reScorePair.FindStringSubmatch(parts[i])
		must(t, m != nil, "season score: ", parts[i])
		pairs = append(pairs, [3]float64{num(t, m[1]), num(t, m[2]), num(t, parts[i+1])})
	}
	line.rounds, line.total = pairs[:len(pairs)-1], pairs[len(pairs)-1]
	return line
}

func checkSeason(t *testing.T, want []seasonLine, got dm.Season) {
	t.Helper()
	must(t, len(want) == len(got.Standing), "season lines")
	for i, w := range want {
		g := got.Standing[i]
		equal(t, w.club, g.Club, "season place ", i+1)
		equal(t, len(w.rounds), len(g.Rounds), "rounds of ", w.club)
		for r, wr := range w.rounds {
			gr := g.Rounds[r]
			equal(t, wr, [3]float64{gr.ScoreFor, gr.ScoreAgainst, float64(gr.MatchPoints)}, w.club, " round ", r+1)
		}
		equal(t, w.total, [3]float64{g.ScoreFor, g.ScoreAgainst, float64(g.MatchPoints)}, w.club, " total")
		equal(t, w.comment, seasonComment(g.ClubStanding), "comment of ", w.club)
	}
}

func seasonComment(s dm.ClubStanding) string {
	var parts []string
	if s.Tied {
		parts = append(parts, "("+strconv.FormatFloat(s.TiedScore, 'f', -1, 64)+")")
	}
	for _, p := range s.Placements {
		parts = append(parts, fmt.Sprintf("%d %d. pl", p.Count, p.Place))
	}
	return strings.Join(parts, ", ")
}

func checkTranscription(t *testing.T, g goldenDivision, p printout) {
	t.Helper()
	equal(t, g.Standing, p.standing, "the transcribed standing is the printout's")
	must(t, len(p.matches) == len(g.Matches), "matches in the printout")
	for i, m := range p.matches {
		equal(t, g.Matches[i], m.score, "transcribed match ", i+1)
	}
}

type agreed struct{ cells, rows int }

func checkDivision(t *testing.T, g goldenDivision, p printout, d dm.DivisionResult, rb *dm.Rulebook) agreed {
	t.Helper()
	var n agreed
	must(t, len(d.Standing) == len(g.Standing), "standing lines")
	for i, want := range g.Standing {
		got := d.Standing[i]
		equal(t, want.Club, got.Club, "standing ", i+1)
		equal(t, want.MatchPoints, got.MatchPoints, "match points of ", want.Club)
		near(t, want.ScoreFor, got.ScoreFor, "score of ", want.Club)
		near(t, want.ScoreAgainst, got.ScoreAgainst, "score against ", want.Club)
	}
	must(t, len(d.Matches) == len(p.matches), "matches")
	for i, m := range d.Matches {
		equal(t, p.matches[i].home+" - "+p.matches[i].away, m.Home+" - "+m.Away, "match order ", i+1)
		equal(t, g.Matches[i], [2]float64{m.HomeScore, m.AwayScore}, "match ", i+1)
	}
	must(t, len(p.grid) == len(rb.Groups), "the grid lists every rulebook group")
	scores := map[string][][2]float64{}
	for _, gr := range d.Groups {
		scores[gr.Name] = gr.Scores
	}
	for _, rg := range rb.Groups {
		want := p.grid[rg.Name]
		must(t, len(want) == len(d.Matches), "grid row ", rg.Name)
		for mi := range d.Matches {
			got := [2]float64{}
			if s, ok := scores[rg.Name]; ok {
				got = s[mi]
			}
			equal(t, want[mi], got, rg.Name, " m", mi+1)
			n.cells++
		}
	}
	for mi, m := range d.Matches {
		equal(t, p.ialt[mi], [2]float64{m.HomeScore, m.AwayScore}, "Ialt m", mi+1)
		n.cells++
	}
	if !g.Transcribed {
		n.rows = checkRows(t, p, d)
	}
	return n
}

func checkRows(t *testing.T, p printout, d dm.DivisionResult) int {
	t.Helper()
	type key struct{ group, club, class, status string }
	var unmatched []string
	pending := map[key][]dm.GroupRow{}
	groupNames := []string{}
	for _, gr := range d.Groups {
		groupNames = append(groupNames, gr.Name)
		for _, r := range gr.Rows {
			k := key{gr.Name, r.Club, r.Class, printedStatus(r)}
			if k.status != "" {
				k.class = ""
			}
			pending[k] = append(pending[k], r)
		}
	}
	printedGroups := []string{}
	for _, row := range p.rows {
		if !slices.Contains(printedGroups, row.group) {
			printedGroups = append(printedGroups, row.group)
		}
		k := key{row.group, row.club, row.class, row.status}
		if row.status != "" {
			k.class = ""
		}
		i := slices.IndexFunc(pending[k], func(r dm.GroupRow) bool {
			return row.status != "" || (r.Place == row.place && r.Time == row.time)
		})
		if i < 0 {
			unmatched = append(unmatched, fmt.Sprintf("%+v", row))
			continue
		}
		got := pending[k][i]
		pending[k] = slices.Delete(pending[k], i, i+1)
		checkPoints(t, row, got, d.Matches)
	}
	for k, rest := range pending {
		if len(rest) > 0 {
			unmatched = append(unmatched, fmt.Sprintf("result rows not in the printout: %+v x%d", k, len(rest)))
		}
	}
	for _, u := range unmatched {
		t.Error("unmatched: ", u)
	}
	equal(t, groupNames, printedGroups, "the groups with rows")
	return len(p.rows)
}

func checkPoints(t *testing.T, row printedRow, got dm.GroupRow, matches []dm.Match) {
	t.Helper()
	var printed []float64
	for mi, m := range matches {
		if m.Home == row.club || m.Away == row.club {
			printed = append(printed, got.Points[mi])
		} else if got.Points[mi] != 0 {
			t.Errorf("%s %s: points in m%d, a match of other clubs", row.group, row.club, mi+1)
		}
	}
	want := row.points
	if len(want) == 0 {
		want = make([]float64, len(printed))
	}
	equal(t, want, printed, "points of ", fmt.Sprintf("%+v", row))
}

func printedStatus(r dm.GroupRow) string {
	if r.Place > 0 {
		return ""
	}
	switch r.Status { //nolint:exhaustive // Only the statuses the printout has a word for.
	case dm.StatusMP:
		return "Fejlst"
	case dm.StatusDNS:
		return "Ej start"
	case dm.StatusDNF:
		return "Ej slut"
	case dm.StatusDSQ:
		return "Disk"
	case dm.StatusOT:
		return "Maxtid"
	default:
		return r.Status.String()
	}
}

func clubByPrinted(t *testing.T, g goldenDivision, printed string) string {
	t.Helper()
	for _, c := range g.Clubs {
		if c.Printed == printed {
			return c.Name
		}
	}
	t.Fatalf("no club printed as %q", printed)
	return ""
}

func matchClubs(t *testing.T, g goldenDivision, pair string) (string, string) {
	t.Helper()
	for _, h := range g.Clubs {
		for _, a := range g.Clubs {
			if pair == h.Printed+" - "+a.Printed {
				return h.Name, a.Name
			}
		}
	}
	t.Fatalf("no clubs in match %q", pair)
	return "", ""
}

const printedClubWidth = 15

func clubInRow(t *testing.T, g goldenDivision, text string) string {
	t.Helper()
	found := ""
	for _, c := range g.Clubs {
		cut := []rune(c.Printed)
		if len(cut) > printedClubWidth {
			cut = cut[:printedClubWidth]
		}
		if strings.Contains(text, string(cut)) {
			must(t, found == "", "two clubs in row ", text)
			found = c.Name
		}
	}
	must(t, found != "", "no club in row ", text)
	return found
}

func num(t *testing.T, s string) float64 {
	t.Helper()
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return f
}
