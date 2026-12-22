package build

import (
	"testing"

	"evc/internal/pack"
)

func TestAddListedFillsOnlyMissingPolls(t *testing.T) {
	polls := map[uint32]*Detail{1: {Poll: Poll{ID: 1, Source: "pack", Text: textFixture}}}
	err := addListed(polls, []byte(`[{"id":1,"date":"2024-01-02","text":{"en":{"q":"a","a":"b","b":"c"}}},
		{"id":2,"worldwide":true,"date":"2024-01-02","text":{"en":{"q":"Don\u2019t?","a":"b","b":"c"}}}]`))
	if err != nil {
		t.Fatal(err)
	}
	if polls[1].Source != "pack" {
		t.Fatal("replaced a poll that already had its question")
	}
	got := polls[2]
	if got.Text["en"].Question != "Don't?" || got.Close.Sub(got.Open).Hours() != 15*24 {
		t.Fatalf("got %+v", got.Poll)
	}
}

var textFixture = map[string]pack.Text{"en": {Question: "q"}}
