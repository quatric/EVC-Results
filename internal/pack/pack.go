// Package pack reads the Everybody Votes Channel's poll packs and map files.
// The layout is documented in Wii-Kaitai's votes.ksy and votes_map.ksy.
package pack

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"time"
	"unicode/utf16"
)

const (
	wrapper  = 0x140 // zero padding and RSA signature before the payload
	maxPack  = 0x10000
	mapBytes = 0xA000
)

var epoch = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// addMinutes splits minutes into days and remainder to avoid int64 nanosecond
// overflow in time.Duration for large uint32 timestamps.
func addMinutes(base time.Time, mins uint32) time.Time {
	const minsPerDay = 24 * 60
	return base.AddDate(0, 0, int(mins/minsPerDay)).Add(time.Duration(mins%minsPerDay) * time.Minute)
}

// Languages is indexed by the pack's language code.
var Languages = []string{"ja", "en", "de", "fr", "es", "it", "nl", "pt", "fr-CA"}

type Text struct {
	Question string `json:"q"`
	A        string `json:"a"`
	B        string `json:"b"`
}

type Question struct {
	ID        uint32
	Genre     uint8
	Subgenre  uint8
	Open      time.Time
	Close     time.Time
	Worldwide bool
	Text      map[string]Text
}

// Split is a two-response tally.
type Split [2]uint32

type Region struct {
	Votes Split
	Seeds [][2]uint8
}

type Tally struct {
	ID          uint32
	Male        Split
	Female      Split
	Predictions Split
}

type National struct {
	Tally
	ShowCounts bool
	MapVersion uint8
	Regions    []Region
}

// Country is one row of a worldwide result. The channel's format holds votes
// then predictions, which is what Nintendo stored. WiiLink's server writes male
// then female votes into the same slots and no predictions.
type Country struct {
	Names  map[string]string
	First  Split
	Second Split
}

type World struct {
	Tally
	Countries []Country
}

type Pack struct {
	Country   uint8
	Questions []Question
	National  []National
	World     []World
	// Skipped counts records dropped because they point outside the file, which
	// some WiiLink packs do.
	Skipped int
}

// Unwrap strips the signed container and decompresses a downloaded pack.
func Unwrap(raw []byte) ([]byte, error) {
	if len(raw) < wrapper+4 {
		return nil, errors.New("pack: too short")
	}
	return decompress(raw[wrapper:])
}

// decompress handles Nintendo's LZ10 and WiiLink's LZ11.
func decompress(d []byte) ([]byte, error) {
	kind := d[0]
	if kind != 0x10 && kind != 0x11 {
		return nil, fmt.Errorf("pack: unknown compression 0x%02x", kind)
	}
	size, i := int(d[1])|int(d[2])<<8|int(d[3])<<16, 4
	if size == 0 || size > maxPack {
		return nil, fmt.Errorf("pack: implausible size %d", size)
	}
	out := make([]byte, 0, size)
	short := errors.New("pack: truncated stream")
	for len(out) < size {
		if i >= len(d) {
			return nil, short
		}
		flags := d[i]
		i++
		for bit := 0; bit < 8 && len(out) < size; bit++ {
			if flags&(0x80>>bit) == 0 {
				if i >= len(d) {
					return nil, short
				}
				out = append(out, d[i])
				i++
				continue
			}
			if i >= len(d) {
				return nil, short
			}
			var length int
			indicator := int(d[i] >> 4)
			switch {
			case kind == 0x10:
				length = indicator + 3
			case indicator == 0:
				if i+2 >= len(d) {
					return nil, short
				}
				length = (int(d[i]&15)<<4 | int(d[i+1]>>4)) + 0x11
				i++
			case indicator == 1:
				if i+3 >= len(d) {
					return nil, short
				}
				length = (int(d[i]&15)<<12 | int(d[i+1])<<4 | int(d[i+2]>>4)) + 0x111
				i += 2
			default:
				length = indicator + 1
			}
			if i+1 >= len(d) {
				return nil, short
			}
			back := (int(d[i]&15)<<8 | int(d[i+1])) + 1
			i += 2
			if back > len(out) {
				return nil, errors.New("pack: bad back reference")
			}
			for ; length > 0 && len(out) < size; length-- {
				out = append(out, out[len(out)-back])
			}
		}
	}
	return out[:size], nil
}

// reader does bounds-checked big-endian reads; the first failure sticks.
type reader struct {
	d   []byte
	err error
}

func (r *reader) bytes(off, n int) []byte {
	if r.err == nil && (off < 0 || n < 0 || off > len(r.d) || n > len(r.d)-off) {
		r.err = fmt.Errorf("pack: read of %d at %d past end %d", n, off, len(r.d))
	}
	if r.err != nil {
		return make([]byte, max(n, 0))
	}
	return r.d[off : off+n]
}

// record reads one table entry; if it runs out of bounds only that entry is lost.
func (p *Pack) record(d []byte, read func(*reader)) bool {
	r := &reader{d: d}
	read(r)
	if r.err != nil {
		p.Skipped++
	}
	return r.err == nil
}

func (r *reader) fail(format string, a ...any) {
	if r.err == nil {
		r.err = fmt.Errorf("pack: "+format, a...)
	}
}

func (r *reader) u8(off int) uint8   { return r.bytes(off, 1)[0] }
func (r *reader) u16(off int) int    { return int(binary.BigEndian.Uint16(r.bytes(off, 2))) }
func (r *reader) u32(off int) uint32 { return binary.BigEndian.Uint32(r.bytes(off, 4)) }
func (r *reader) off(off int) int    { return int(r.u32(off)) }
func (r *reader) split(off int) Split {
	return Split{r.u32(off), r.u32(off + 4)}
}

func (r *reader) str(off int) string {
	var units []uint16
	for r.err == nil {
		u := uint16(r.u16(off + 2*len(units)))
		if u == 0 {
			break
		}
		units = append(units, u)
	}
	return string(utf16.Decode(units))
}

// Parse decodes a decompressed pack, rejecting anything with a bad size or CRC.
func Parse(d []byte) (*Pack, error) {
	if len(d) < 0x45 || int(binary.BigEndian.Uint32(d[4:])) != len(d) {
		return nil, errors.New("pack: size mismatch")
	}
	if crc32.ChecksumIEEE(d[12:]) != binary.BigEndian.Uint32(d[8:]) {
		return nil, errors.New("pack: CRC mismatch")
	}
	r := &reader{d: d}
	p := &Pack{Country: r.u8(0x10)}

	contentCount, content := int(r.u8(0x1e)), r.off(0x1f)
	nqCount, nq := int(r.u8(0x14)), r.off(0x15)
	wqCount, wq := int(r.u8(0x19)), r.off(0x1a)
	nrCount, nr := int(r.u8(0x23)), r.off(0x24)
	nrdCount, detail, positions := r.u16(0x28), r.off(0x2a), r.off(0x30)
	wrCount, wr := int(r.u8(0x34)), r.off(0x35)
	wrdCount, wrd, names := r.u16(0x39), r.off(0x3b), r.off(0x41)
	if r.err != nil {
		return nil, r.err
	}

	questions := func(count, table int, worldwide bool) {
		for i := range count {
			var q Question
			var languages, first int
			ok := p.record(d, func(r *reader) {
				at := table + 19*i
				q = Question{
					ID:        r.u32(at),
					Genre:     r.u8(at + 4),
					Subgenre:  r.u8(at + 5),
					Open:      addMinutes(epoch, r.u32(at+6)),
					Close:     addMinutes(epoch, r.u32(at+10)),
					Worldwide: worldwide,
					Text:      map[string]Text{},
				}
				languages, first = int(r.u8(at+14)), r.off(at+15)
			})
			if !ok {
				continue
			}
			if first < 0 || first >= contentCount {
				continue
			}
			end := contentCount
			if languages < contentCount-first {
				end = first + languages
			}
			for j := first; j < end; j++ {
				p.record(d, func(r *reader) {
					e := content + 13*j
					code := int(r.u8(e))
					t := Text{r.str(r.off(e + 1)), r.str(r.off(e + 5)), r.str(r.off(e + 9))}
					if r.err == nil && code < len(Languages) && t.Question != "" {
						q.Text[Languages[code]] = t
					}
				})
			}
			if len(q.Text) > 0 {
				p.Questions = append(p.Questions, q)
			}
		}
	}
	questions(nqCount, nq, false)
	questions(wqCount, wq, true)

	tallyAt := func(r *reader, at int) Tally {
		return Tally{ID: r.u32(at), Male: r.split(at + 4), Female: r.split(at + 12), Predictions: r.split(at + 20)}
	}

	for i := range nrCount {
		var n National
		var regions, first int
		if !p.record(d, func(r *reader) {
			at := nr + 35*i
			n = National{Tally: tallyAt(r, at), ShowCounts: r.u8(at+28) != 0, MapVersion: r.u8(at + 29)}
			regions, first = int(r.u8(at+30)), r.off(at+31)
		}) {
			continue
		}
		for j := range min(regions, 70) {
			var reg Region
			// A region that cannot be read stays as an empty placeholder so the
			// ones after it keep their positions.
			p.record(d, func(r *reader) {
				if first < 0 || first >= nrdCount || j >= nrdCount-first {
					r.fail("region detail %d of %d", first+j, nrdCount)
					return
				}
				e := detail + 13*(first+j)
				reg.Votes = r.split(e)
				seeds, start := int(r.u8(e+8)), r.off(e+9)
				if start < 0 {
					r.fail("region seeds offset %d", start)
					return
				}
				for k := range seeds {
					if start > len(d)/2 || k > len(d)/2-start {
						r.fail("region seed %d past end", start+k)
						reg.Seeds = nil
						return
					}
					b := r.bytes(positions+2*(start+k), 2)
					if r.err != nil {
						reg.Seeds = nil
						return
					}
					reg.Seeds = append(reg.Seeds, [2]uint8{b[0], b[1]})
				}
			})
			n.Regions = append(n.Regions, reg)
		}
		p.National = append(p.National, n)
	}

	for i := range wrCount {
		var w World
		var count, first int
		if !p.record(d, func(r *reader) {
			at := wr + 33*i
			w.Tally = tallyAt(r, at)
			count, first = int(r.u8(at+28)), r.off(at+29)
		}) {
			continue
		}
		for j := range count {
			c := Country{Names: map[string]string{}}
			// Some WiiLink results name countries although the table is empty.
			ok := p.record(d, func(r *reader) {
				if first < 0 || first >= wrdCount || j >= wrdCount-first {
					r.fail("country detail %d of %d", first+j, wrdCount)
					return
				}
				e := wrd + 26*(first+j)
				c.First, c.Second = r.split(e+4), r.split(e+12)
				nameCount, nameFirst := int(r.u8(e+21)), r.off(e+22)
				if nameFirst < 0 {
					r.fail("country name offset %d", nameFirst)
					return
				}
				for k := range nameCount {
					if r.err != nil {
						break
					}
					if nameFirst > len(d)/5 || k > len(d)/5-nameFirst {
						r.fail("country name %d past end", nameFirst+k)
						break
					}
					n := names + 5*(nameFirst+k)
					if code := int(r.u8(n)); code < len(Languages) {
						c.Names[Languages[code]] = r.str(r.off(n + 1))
					}
				}
			})
			if ok {
				w.Countries = append(w.Countries, c)
			}
		}
		p.World = append(p.World, w)
	}
	return p, r.err
}

// Decode unwraps and parses a file as downloaded.
func Decode(raw []byte) (*Pack, error) {
	d, err := Unwrap(raw)
	if err != nil {
		return nil, err
	}
	return Parse(d)
}

// Map is a decoded CCC/image/mapN.bin.
type Map struct {
	Mask    []byte // 256x256, 1 bit per pixel
	Outline []byte // 256x256, 4 bits per pixel
}

func ParseMap(raw []byte) (*Map, error) {
	if len(raw) != wrapper+mapBytes {
		return nil, fmt.Errorf("pack: map is %d bytes", len(raw))
	}
	d := raw[wrapper:]
	return &Map{Mask: d[:0x2000], Outline: d[0x2000:]}, nil
}

func (m *Map) set(x, y int) bool { return m.Mask[y*32+x/8]>>(7-x%8)&1 == 1 }

// Fill writes id into dst (256x256) for every pixel reachable from the seed,
// the same four-way flood fill the channel runs.
func (m *Map) Fill(dst []byte, seed [2]uint8, id byte) {
	if len(dst) < 256*256 || len(m.Mask) < 0x2000 {
		return
	}
	stack := [][2]int{{int(seed[0]), int(seed[1])}}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := p[0], p[1]
		if x < 0 || y < 0 || x > 255 || y > 255 || dst[y*256+x] != 0 || !m.set(x, y) {
			continue
		}
		dst[y*256+x] = id
		stack = append(stack, [2]int{x - 1, y}, [2]int{x + 1, y}, [2]int{x, y - 1}, [2]int{x, y + 1})
	}
}
