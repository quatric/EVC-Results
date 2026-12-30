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
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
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

// get fetches path and saves it only if valid accepts the bytes. WiiLink answers
// unknown paths with a 200 placeholder page, so validation is what detects them.
func (s *syncer) get(ctx context.Context, path string, valid func([]byte) error) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(s.base, "/")+"/"+path, nil)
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
	const maxBody = 1 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return false, err
	}
	if len(body) > maxBody {
		return false, fmt.Errorf("%s: response too large (> %d bytes)", path, maxBody)
	}
	if valid(body) != nil {
		return false, nil
	}
	cleanMirror, err := filepath.Abs(s.mirror)
	if err != nil {
		return false, err
	}
	file := filepath.Join(cleanMirror, filepath.FromSlash(path))
	if !strings.HasPrefix(file, cleanMirror+string(os.PathSeparator)) {
		return false, fmt.Errorf("invalid path: %s", path)
	}
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(dir, ".evc-*.tmp")
	if err != nil {
		return false, err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return false, err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return false, err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		os.Remove(tmpName)
		return false, err
	}
	if err := os.Rename(tmpName, file); err != nil {
		os.Remove(tmpName)
		return false, err
	}
	return true, nil
}

func isPack(b []byte) error { _, err := pack.Decode(b); return err }
func isMap(b []byte) error  { _, err := pack.ParseMap(b); return err }

func (s *syncer) have(path string) bool {
	info, err := os.Stat(filepath.Join(s.mirror, filepath.FromSlash(path)))
	return err == nil && !info.IsDir() && info.Size() > 0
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

	if *days < 0 {
		log.Fatal("days must be non-negative")
	}
	if *every <= 0 {
		log.Fatal("every must be positive")
	}
	s := &syncer{
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("too many redirects")
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return fmt.Errorf("disallowed redirect scheme: %s", req.URL.Scheme)
				}
				if req.URL.Host != via[0].URL.Host {
					return fmt.Errorf("disallowed redirect host: %s", req.URL.Host)
				}
				return nil
			},
		},
		base:   *base,
		mirror: *mirror,
		days:   *days,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
		ticker := time.NewTicker(*every)
		defer ticker.Stop()
		for {
			if err := once(); err != nil && !errors.Is(err, context.Canceled) {
				log.Print(err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	default:
		err = errors.New("usage: evc [flags] build|sync|watch")
	}
	if err != nil {
		log.Fatal(err)
	}
}
