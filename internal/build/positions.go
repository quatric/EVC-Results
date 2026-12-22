package build

import (
	_ "embed"
	"encoding/json"

	"evc/internal/pack"
)

// positions.json is WiiLink's own position table (positionTable and
// positionData in github.com/WiiLink24/EVC): country, then region ID, then the
// map points that belong to the region. Nintendo's results use the same points.
//
// Corrected here where that table disagrees with Nintendo's points and the map:
// Brazil (Paraná, Roraima), Colombia (from Caquetá and Chocó, and a one-place
// shift from 27), Panama (Bocas del Toro, Darién, Herrera), the Netherlands
// (Groningen to South Holland shifted) and Spain (Andalusia's point, and two
// extra copies of La Rioja's).
//
//go:embed positions.json
var positionsJSON []byte

func knownSeeds() map[int]map[int][][2]uint8 {
	var out map[int]map[int][][2]uint8
	if err := json.Unmarshal(positionsJSON, &out); err != nil {
		panic(err) // the file is compiled in and covered by tests
	}
	return out
}

// transposed reports whether a result's country rows are stored as
// (male 1, female 1, male 2, female 2), as at least one early WiiLink file is,
// rather than (male 1, male 2, female 1, female 2).
func transposed(w pack.World) bool {
	var a, b pack.Split
	for _, c := range w.Countries {
		a[0], a[1] = a[0]+c.First[0], a[1]+c.First[1]
		b[0], b[1] = b[0]+c.Second[0], b[1]+c.Second[1]
	}
	if a == w.Male && b == w.Female {
		return false
	}
	return a == pack.Split{w.Male[0], w.Female[0]} && b == pack.Split{w.Male[1], w.Female[1]}
}
