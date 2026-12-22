// Command evc mirrors WiiLink's Everybody Votes files and builds the site data.
//
//	evc build   rebuild JSON from the mirror
//	evc sync    fetch anything new, then build
//	evc watch   sync on a schedule
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"evc/internal/build"
	"evc/internal/pack"
)

var countries = []int{1, 10, 16, 18, 20, 21, 22, 25, 30, 36, 40, 42, 49, 52, 65, 66, 67,
	74, 76, 77, 78, 79, 82, 83, 88, 94, 95, 96, 97, 98, 105, 107, 108, 110}

type syncer struct {
	client *http.Client
	base   string
	mirror string
	days   int
}

var errMissing = errors.New("not published")

// get fetches path and saves it only if valid accepts the bytes. WiiLink answers
// unknown paths with a 200 placeholder page, so validation is what detects them.
func (s *syncer) get(ctx context.Context, path string, valid func([]byte) error) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.base+"/"+path, nil)
	if err != nil {
		return false, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusForbidden {
		return false, nil
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("%s: %s", path, res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return false, err
	}
	if valid(body) != nil {
		return false, nil
	}
	file := filepath.Join(s.mirror, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return false, err
	}
	if err := os.WriteFile(file+".tmp", body, 0o644); err != nil {
		return false, err
	}
	return true, os.Rename(file+".tmp", file)
}

func isPack(b []byte) error { _, err := pack.Decode(b); return err }
func isMap(b []byte) error  { _, err := pack.ParseMap(b); return err }

func (s *syncer) have(path string) bool {
	info, err := os.Stat(filepath.Join(s.mirror, filepath.FromSlash(path)))
	return err == nil && info.Size() > 0
}

// run asks for today's voting.bin everywhere, then for dated files of the last
// few days. Country 049 is probed first and other countries are only asked for
// dates it has, which keeps the load on the server small.
func (s *syncer) run(ctx context.Context) error {
	saved, failed := 0, 0
	fetch := func(path string, valid func([]byte) error) {
		ok, err := s.get(ctx, path, valid)
		if err != nil {
			failed++
			log.Print(err)
		}
		if ok {
			saved++
		}
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
	for _, c := range countries {
		fetch(fmt.Sprintf("%03d/voting.bin", c), isPack)
		for v := 1; v <= 2; v++ {
			if p := fmt.Sprintf("%03d/image/map%d.bin", c, v); !s.have(p) {
				fetch(p, isMap)
			}
		}
	}
	today := time.Now().UTC()
	for back := s.days; back >= 0 && ctx.Err() == nil; back-- {
		d := today.AddDate(0, 0, -back)
		for _, kind := range []string{"q", "r"} {
			name := fmt.Sprintf("%d/%02d%02d_%s.bin", d.Year(), d.Month(), d.Day(), kind)
			if probe := "049/" + name; !s.have(probe) {
				fetch(probe, isPack)
				if !s.have(probe) {
					continue
				}
			}
			for _, c := range countries {
				if p := fmt.Sprintf("%03d/%s", c, name); !s.have(p) {
					fetch(p, isPack)
				}
			}
		}
	}
	log.Printf("sync: %d files saved, %d requests failed", saved, failed)
	return ctx.Err()
}

func main() {
	mirror := flag.String("mirror", "data/mirror", "mirror of WiiLink's files")
	archive := flag.String("archive", "data/archive", "optional mirror of Nintendo's original files")
	out := flag.String("out", "data/site", "directory for the generated JSON")
	base := flag.String("base", "http://vt.wiilink24.com", "file server")
	days := flag.Int("days", 21, "how far back sync looks for dated files")
	every := flag.Duration("every", time.Hour, "watch interval")
	flag.Parse()

	s := &syncer{&http.Client{Timeout: 30 * time.Second}, *base, *mirror, *days}
	ctx := context.Background()
	mirrors := []build.Mirror{
		{Name: "nintendo", Dir: *archive},
		{Name: "wiilink", Dir: *mirror, Ordered: true},
	}
	if _, err := os.Stat(*archive); err != nil {
		mirrors = mirrors[1:]
	}
	once := func() error {
		if err := s.run(ctx); err != nil {
			return err
		}
		return build.Run(mirrors, *out)
	}
	var err error
	switch flag.Arg(0) {
	case "build":
		err = build.Run(mirrors, *out)
	case "sync":
		err = once()
	case "watch":
		for {
			if err := once(); err != nil {
				log.Print(err)
			}
			time.Sleep(*every)
		}
	default:
		err = errors.New("usage: evc [flags] build|sync|watch")
	}
	if err != nil {
		log.Fatal(err)
	}
}
