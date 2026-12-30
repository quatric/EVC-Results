package pack

import (
	"os"
	"testing"
)

func decode(t *testing.T, name string) *Pack {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNationalRegionsAddUp(t *testing.T) {
	p := decode(t, "national_r.bin")
	if len(p.National) != 1 || p.Skipped != 0 {
		t.Fatalf("got %d results, %d skipped", len(p.National), p.Skipped)
	}
	n := p.National[0]
	var sum Split
	for _, r := range n.Regions {
		sum[0] += r.Votes[0]
		sum[1] += r.Votes[1]
	}
	want := Split{n.Male[0] + n.Female[0], n.Male[1] + n.Female[1]}
	// Voters who set no region count nationally but in no region.
	if sum[0] > want[0] || sum[1] > want[1] || sum[0]+sum[1] < (want[0]+want[1])*9/10 {
		t.Errorf("regions sum to %v, national is %v", sum, want)
	}
}

func TestCountryDetailStopsAtTableCount(t *testing.T) {
	p := decode(t, "broken_world_r.bin")
	if len(p.World) != 1 || len(p.World[0].Countries) != 0 {
		t.Fatalf("read countries from an empty table: %+v", p.World)
	}
	if p.World[0].Male != (Split{374, 170}) || p.Skipped == 0 {
		t.Errorf("totals %v, skipped %d", p.World[0].Male, p.Skipped)
	}
}

func TestRejectsBadInput(t *testing.T) {
	raw, _ := os.ReadFile("testdata/national_r.bin")
	for name, b := range map[string][]byte{
		"placeholder page": make([]byte, 513),
		"truncated":        raw[:len(raw)/2],
		"empty":            nil,
	} {
		if _, err := Decode(b); err == nil {
			t.Errorf("%s: decoded", name)
		}
	}
}

func TestFillStaysInsideMask(t *testing.T) {
	m := &Map{Mask: make([]byte, 0x2000)}
	m.Mask[0] = 0b11010000 // pixels 0,1 and 3 of row 0
	dst := make([]byte, 0x10000)
	m.Fill(dst, [2]uint8{0, 0}, 7)
	if dst[0] != 7 || dst[1] != 7 || dst[2] != 0 || dst[3] != 0 {
		t.Errorf("filled %v", dst[:4])
	}
}

func TestNintendoCountryRowsAreVotesAndPredictions(t *testing.T) {
	w := decode(t, "nintendo_world_r.bin").World[0]
	var votes, predictions Split
	for _, c := range w.Countries {
		for i := range 2 {
			votes[i] += c.First[i]
			predictions[i] += c.Second[i]
		}
	}
	if want := (Split{w.Male[0] + w.Female[0], w.Male[1] + w.Female[1]}); votes != want {
		t.Errorf("country votes %v, world %v", votes, want)
	}
	if predictions != w.Predictions {
		t.Errorf("country predictions %v, world %v", predictions, w.Predictions)
	}
}

func TestAddMinutesNoOverflow(t *testing.T) {
	got := addMinutes(epoch, 200_000_000)
	if !got.After(epoch) {
		t.Fatalf("expected date after epoch, got %v", got)
	}
	if diff := got.Sub(addMinutes(epoch, 199_999_999)); diff != 60*1e9 {
		t.Fatalf("expected 1 minute step, got %v", diff)
	}
}
