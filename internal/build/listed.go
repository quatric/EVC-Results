package build

import (
	_ "embed"
	"encoding/json"
	"time"

	"evc/internal/pack"
)

//go:embed wiilink-polls.json
var wiilinkPolls []byte

// listed is a question from WiiLink's public list, which carries no results.
type listed struct {
	ID        uint32               `json:"id"`
	Worldwide bool                 `json:"worldwide"`
	Genre     uint8                `json:"genre"`
	Date      string               `json:"date"`
	Text      map[string]pack.Text `json:"text"`
}

// noSubgenre marks a poll whose second category byte is not known.
const noSubgenre = 255

// addListed adds the listed questions that no results or question file has.
func addListed(polls map[uint32]*Detail, data []byte) error {
	var rows []listed
	if err := json.Unmarshal(data, &rows); err != nil {
		return err
	}
	for _, q := range rows {
		if d := polls[q.ID]; d != nil && len(d.Text) > 0 {
			continue
		}
		open, err := time.Parse(time.DateOnly, q.Date)
		if err != nil {
			return err
		}
		days := 7
		if q.Worldwide {
			days = 15
		}
		for lang, t := range q.Text {
			q.Text[lang] = pack.Text{Question: clean(t.Question), A: clean(t.A), B: clean(t.B)}
		}
		d := &Detail{Poll: Poll{q.ID, q.Worldwide, q.Genre, noSubgenre, open, open.AddDate(0, 0, days), q.Text, "wiilink-api"}}
		if old := polls[q.ID]; old != nil {
			d.National, d.World = old.National, old.World
		} else {
			d.National = map[int]*National{}
		}
		polls[q.ID] = d
	}
	return nil
}
