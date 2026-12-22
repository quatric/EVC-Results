package build

import (
	"testing"

	"evc/internal/pack"
)

func TestRegionsPlacedBySeedThenOrder(t *testing.T) {
	seeds := map[int][][2]uint8{2: {{10, 10}}, 3: {{20, 20}}}
	records := []pack.Region{
		{Votes: pack.Split{5, 1}, Seeds: [][2]uint8{{20, 20}}}, // Nintendo order: really region 3
		{Votes: pack.Split{2, 2}},
	}
	got, lost := regions(records, false, seeds)
	if got[3] != (pack.Split{5, 1}) || len(got) != 1 || lost != 1 {
		t.Errorf("unordered: %v, lost %d", got, lost)
	}
	got, lost = regions([]pack.Region{{Votes: pack.Split{2, 2}}}, true, seeds)
	if got[2] != (pack.Split{2, 2}) || lost != 0 {
		t.Errorf("ordered: %v, lost %d", got, lost)
	}
}

func TestCleanTurnsLiteralNewlines(t *testing.T) {
	if got := clean(`one\ntwo `); got != "one\ntwo" {
		t.Errorf("%q", got)
	}
}

func TestPublishedPositionsCoverMapCountries(t *testing.T) {
	seeds := canonicalSeeds(nil)
	if len(seeds[49]) != 52 || len(seeds[1]) != 47 {
		t.Errorf("49 has %d regions, 1 has %d", len(seeds[49]), len(seeds[1]))
	}
	// Any of a region's points identifies it, not only the first.
	got, lost := regions([]pack.Region{{Votes: pack.Split{1, 2}, Seeds: seeds[1][48][1:]}}, false, seeds[1])
	if got[48] != (pack.Split{1, 2}) || lost != 0 {
		t.Errorf("got %v, lost %d", got, lost)
	}
}

func TestTransposedCountryRows(t *testing.T) {
	w := pack.World{
		Tally:     pack.Tally{Male: pack.Split{287, 67}, Female: pack.Split{75, 32}},
		Countries: []pack.Country{{First: pack.Split{287, 75}, Second: pack.Split{67, 32}}},
	}
	if !transposed(w) {
		t.Error("male/female pairs per response not recognised")
	}
	w.Countries[0] = pack.Country{First: pack.Split{287, 67}, Second: pack.Split{75, 32}}
	if transposed(w) {
		t.Error("normal layout reported as transposed")
	}
}

func TestPositionTableHasOneRegionPerPoint(t *testing.T) {
	for country, ids := range knownSeeds() {
		owner := map[[2]uint8]int{}
		for id, points := range ids {
			for _, p := range points {
				if other, taken := owner[p]; taken {
					t.Errorf("country %d: point %v is in regions %d and %d", country, p, other, id)
				}
				owner[p] = id
			}
		}
	}
}

func TestOrderedRowsKeepTheirIndex(t *testing.T) {
	seeds := canonicalSeeds(nil)
	got, _ := regions([]pack.Region{{Votes: pack.Split{3, 4}, Seeds: seeds[94][11]}}, true, seeds[94])
	if got[2] != (pack.Split{3, 4}) {
		t.Errorf("got %v", got)
	}
}

func TestCleanUsesPlainPunctuation(t *testing.T) {
	got := clean("\u201cDon\u2019t\u201d \u2014 wait\u2026")
	if want := `"Don't" - wait...`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
