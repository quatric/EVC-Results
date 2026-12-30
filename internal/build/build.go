// Package build turns a mirror of the channel's files into the JSON the site reads.
package build

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"evc/internal/pack"
)

type Poll struct {
	ID        uint32               `json:"id"`
	Worldwide bool                 `json:"worldwide"`
	Genre     uint8                `json:"genre"`
	Subgenre  uint8                `json:"subgenre"`
	Open      time.Time            `json:"open"`
	Close     time.Time            `json:"close"`
	Text      map[string]pack.Text `json:"text"`
	Source    string               `json:"source"`
}

type Tally struct {
	Male        pack.Split `json:"male"`
	Female      pack.Split `json:"female"`
	Predictions pack.Split `json:"predictions"`
}

type National struct {
	Tally
	ShowCounts bool `json:"showCounts"`
	// Regions maps a Wii region ID to its vote split.
	Regions map[int]pack.Split `json:"regions"`
	// seeds ties each region record to a place on the map.
	records []pack.Region
	ordered bool
}

// WorldCountry has votes from both sources, predictions only from Nintendo's
// files and the gender split only from WiiLink's.
type WorldCountry struct {
	Names       map[string]string `json:"names"`
	Votes       pack.Split        `json:"votes"`
	Predictions *pack.Split       `json:"predictions,omitempty"`
	Male        *pack.Split       `json:"male,omitempty"`
	Female      *pack.Split       `json:"female,omitempty"`
}

func worldCountry(c pack.Country, gendered bool) WorldCountry {
	a, b := c.First, c.Second
	if gendered {
		return WorldCountry{Names: c.Names, Votes: pack.Split{a[0] + b[0], a[1] + b[1]}, Male: &a, Female: &b}
	}
	return WorldCountry{Names: c.Names, Votes: a, Predictions: &b}
}

type World struct {
	Tally
	Countries []WorldCountry `json:"countries"`
}

// Detail is data/polls/<id>.json.
type Detail struct {
	Poll
	National map[int]*National `json:"national"`
	World    *World            `json:"world,omitempty"`
}

// Summary is one row of data/index.json.
type Summary struct {
	Poll
	Countries []int              `json:"countries"`
	National  map[int]pack.Split `json:"nationalTotals,omitempty"`
	World     pack.Split         `json:"worldTotals"`
}

type Index struct {
	Generated time.Time `json:"generated"`
	Countries []int     `json:"countries"`
	Maps      []int     `json:"maps"`
	Polls     []Summary `json:"polls"`
}

var (
	countryDir = regexp.MustCompile(`^\d{3}$`)
	dated      = regexp.MustCompile(`^\d{4}_[qr]\.bin$`)
)

// Mirror is a directory holding one server's files.
type Mirror struct {
	Name string
	Dir  string
	// Ordered marks WiiLink's generator: region records are listed by region ID
	// (Nintendo shuffles them) and country rows hold male and female votes
	// (Nintendo's hold votes and predictions).
	Ordered bool
}

type source struct {
	mirror  Mirror
	path    string
	country int // 0 for the worldwide folder
	// rank orders files oldest first so newer data wins.
	rank string
}

func sources(m Mirror) ([]source, error) {
	var out []source
	mirror := m.Dir
	err := filepath.WalkDir(mirror, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(mirror, path)
		if err != nil {
			return err
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if !countryDir.MatchString(parts[0]) && parts[0] != "world" {
			return nil
		}
		code, _ := strconv.Atoi(parts[0])
		if parts[0] != "world" && code == 0 {
			return nil
		}
		switch {
		case len(parts) == 2 && parts[1] == "voting.bin":
			out = append(out, source{m, path, code, "9999"})
		case len(parts) == 3 && dated.MatchString(parts[2]):
			out = append(out, source{m, path, code, parts[1] + parts[2]})
		}
		return nil
	})
	return out, err
}

func total(s ...pack.Split) (n uint64) {
	for _, v := range s {
		n += uint64(v[0]) + uint64(v[1])
	}
	return n
}

func tally(t pack.Tally) Tally { return Tally{t.Male, t.Female, t.Predictions} }

// Run reads every pack in the mirrors and writes index, polls and maps under out.
func Run(mirrors []Mirror, out string) error {
	var files []source
	for _, m := range mirrors {
		found, err := sources(m)
		if err != nil {
			return err
		}
		files = append(files, found...)
	}
	slices.SortStableFunc(files, func(a, b source) int { return strings.Compare(a.rank, b.rank) })
	polls := map[uint32]*Detail{}
	detail := func(id uint32) *Detail {
		d := polls[id]
		if d == nil {
			d = &Detail{Poll: Poll{ID: id}, National: map[int]*National{}}
			polls[id] = d
		}
		return d
	}
	mapVersion := map[int]uint8{}
	countries := map[int]bool{}
	bad, skipped := 0, 0
	for _, f := range files {
		raw, err := os.ReadFile(f.path)
		if err != nil {
			return err
		}
		p, err := pack.Decode(raw)
		if err != nil {
			bad++
			continue
		}
		skipped += p.Skipped
		if f.country != 0 {
			countries[f.country] = true
		}
		for _, q := range p.Questions {
			d := detail(q.ID)
			text := d.Text
			if text == nil {
				text = map[string]pack.Text{}
			}
			for lang, t := range q.Text {
				text[lang] = pack.Text{Question: clean(t.Question), A: clean(t.A), B: clean(t.B)}
			}
			d.Poll = Poll{q.ID, q.Worldwide, q.Genre, q.Subgenre, q.Open, q.Close, text, f.mirror.Name}
		}
		for _, n := range p.National {
			if f.country == 0 || total(n.Male, n.Female, n.Predictions) == 0 {
				continue
			}
			detail(n.ID).National[f.country] = &National{Tally: tally(n.Tally), ShowCounts: n.ShowCounts, records: n.Regions, ordered: f.mirror.Ordered}
			mapVersion[f.country] = max(mapVersion[f.country], n.MapVersion)
		}
		for _, w := range p.World {
			if total(w.Male, w.Female, w.Predictions) == 0 {
				continue
			}
			world := &World{Tally: tally(w.Tally), Countries: []WorldCountry{}}
			swap := f.mirror.Ordered && transposed(w)
			for _, c := range w.Countries {
				if swap {
					c.First, c.Second = pack.Split{c.First[0], c.Second[0]}, pack.Split{c.First[1], c.Second[1]}
				}
				if total(c.First, c.Second) > 0 {
					world.Countries = append(world.Countries, worldCountry(c, f.mirror.Ordered))
				}
			}
			if d := detail(w.ID); d.World == nil || len(world.Countries) >= len(d.World.Countries) {
				d.World = world
			}
		}
	}

	seeds := canonicalSeeds(polls)
	unplaced := 0
	for _, d := range polls {
		for code, n := range d.National {
			var lost int
			n.Regions, lost = regions(n.records, n.ordered, seeds[code])
			unplaced += lost
		}
	}

	if err := os.MkdirAll(filepath.Join(out, "polls"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "maps"), 0o755); err != nil {
		return err
	}
	if err := addListed(polls, wiilinkPolls); err != nil {
		return err
	}
	index := Index{Generated: time.Now().UTC(), Countries: []int{}, Maps: []int{}, Polls: []Summary{}}
	for code := range countries {
		index.Countries = append(index.Countries, code)
		ok, err := writeMap(mirrors, out, code, mapVersion[code], seeds[code])
		if err != nil {
			return err
		}
		if ok {
			index.Maps = append(index.Maps, code)
		}
	}
	slices.Sort(index.Countries)
	slices.Sort(index.Maps)

	for id, d := range polls {
		if len(d.Text) == 0 {
			continue // results for a question no pack described
		}
		s := Summary{Poll: d.Poll, Countries: []int{}}
		for code := range d.National {
			s.Countries = append(s.Countries, code)
		}
		slices.Sort(s.Countries)
		for code, n := range d.National {
			if s.National == nil {
				s.National = map[int]pack.Split{}
			}
			s.National[code] = pack.Split{n.Male[0] + n.Female[0], n.Male[1] + n.Female[1]}
		}
		if d.World != nil {
			m, f := d.World.Male, d.World.Female
			s.World = pack.Split{m[0] + f[0], m[1] + f[1]}
		}
		index.Polls = append(index.Polls, s)
		if err := writeJSON(filepath.Join(out, "polls", strconv.FormatUint(uint64(id), 10)+".json"), d); err != nil {
			return err
		}
	}
	slices.SortFunc(index.Polls, func(a, b Summary) int {
		if c := b.Open.Compare(a.Open); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})
	log.Printf("build: %d files (%d not packs, %d bad records skipped), %d polls, %d countries, %d maps, %d regional tallies unplaced",
		len(files), bad, skipped, len(index.Polls), len(index.Countries), len(index.Maps), unplaced)
	return writeJSON(filepath.Join(out, "index.json"), index)
}

// canonicalSeeds learns, per country, which seeds belong to which region ID.
// WiiLink lists region records in ID order (the first is ID 2), so the record
// position names the region; the most common seed list for it wins.
func canonicalSeeds(polls map[uint32]*Detail) map[int]map[int][][2]uint8 {
	type key struct{ country, id int }
	votes := map[key]map[string]int{}
	lists := map[string][][2]uint8{}
	for _, d := range polls {
		for code, n := range d.National {
			for i, r := range n.records {
				if !n.ordered || len(r.Seeds) == 0 {
					continue
				}
				b := make([]byte, 0, 2*len(r.Seeds))
				for _, s := range r.Seeds {
					b = append(b, s[0], s[1])
				}
				k := key{code, i + 2}
				if votes[k] == nil {
					votes[k] = map[string]int{}
				}
				votes[k][string(b)]++
				lists[string(b)] = r.Seeds
			}
		}
	}
	// Points learned from the results are used only for countries without a table.
	out := map[int]map[int][][2]uint8{}
	for k, c := range votes {
		best, n := "", 0
		for s, count := range c {
			if count > n || (count == n && s < best) {
				best, n = s, count
			}
		}
		if out[k.country] == nil {
			out[k.country] = map[int][][2]uint8{}
		}
		out[k.country][k.id] = lists[best]
	}
	for country, ids := range knownSeeds() {
		out[country] = ids
	}
	return out
}

// regions assigns each record a region ID: by its first seed when that is a
// known one, otherwise by position if the source lists records in ID order. It
// also reports how many tallies could not be placed.
func regions(records []pack.Region, ordered bool, seeds map[int][][2]uint8) (map[int]pack.Split, int) {
	bySeed := map[[2]uint8]int{}
	for id, points := range seeds {
		for _, s := range points {
			bySeed[s] = id
		}
	}
	out, lost := map[int]pack.Split{}, 0
	for i, r := range records {
		if total(r.Votes) == 0 {
			continue
		}
		// An ordered row's index is its region; its points can be wrong.
		id := 0
		if ordered {
			id = i + 2
		} else {
			for _, s := range r.Seeds {
				if found, ok := bySeed[s]; ok {
					id = found
					break
				}
			}
		}
		if id == 0 {
			lost++
			continue
		}
		out[id] = r.Votes
	}
	return out, lost
}

type mapFile struct {
	Regions string `json:"regions"` // 65536 bytes: region ID per pixel
	Outline string `json:"outline"` // 32768 bytes: 4-bit ink per pixel
}

func writeMap(mirrors []Mirror, out string, code int, version uint8, seeds map[int][][2]uint8) (bool, error) {
	if version == 0 || len(seeds) == 0 {
		return false, nil
	}
	var raw []byte
	err := os.ErrNotExist
	// Later mirrors take precedence.
	for i := len(mirrors) - 1; i >= 0 && err != nil; i-- {
		raw, err = os.ReadFile(filepath.Join(mirrors[i].Dir, pad(code), "image", "map"+strconv.Itoa(int(version))+".bin"))
	}
	if err != nil {
		return false, nil
	}
	m, err := pack.ParseMap(raw)
	if err != nil {
		return false, nil
	}
	pixels := make([]byte, 256*256)
	ids := make([]int, 0, len(seeds))
	for id := range seeds {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if id <= 0 || id > 255 {
			continue
		}
		for _, s := range seeds[id] {
			m.Fill(pixels, s, byte(id))
		}
	}
	return true, writeJSON(filepath.Join(out, "maps", pad(code)+".json"), mapFile{
		base64.StdEncoding.EncodeToString(pixels),
		base64.StdEncoding.EncodeToString(m.Outline),
	})
}

func pad(code int) string {
	s := strconv.Itoa(code)
	return strings.Repeat("0", max(3-len(s), 0)) + s
}

// Curly and full-width punctuation in the questions becomes the plain kind.
var plain = strings.NewReplacer(
	`\n`, "\n",
	"\u2018", "'", "\u2019", "'", "\u201a", "'", "\u2039", "'", "\u203a", "'",
	"\u201c", `"`, "\u201d", `"`, "\u201e", `"`, "\u00ab", `"`, "\u00bb", `"`,
	"\u2026", "...", "\u2013", "-", "\u2014", "-", "\uff0c", ", ",
)

func clean(s string) string { return strings.TrimSpace(plain.Replace(s)) }

// writeJSON replaces the file atomically so the site never reads half of one.
// Unchanged files are left alone, so hourly rebuilds do not rewrite every poll.
func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		return nil
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".evc-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}
