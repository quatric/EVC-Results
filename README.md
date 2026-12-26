# Everybody Votes Channel Results

Unofficial archive of polls and results from the Wii's Everybody Votes Channel.
Not affiliated with Nintendo or WiiLink.

- `cmd/evc`: Go tool that mirrors WiiLink's files and writes the site's JSON.
- `web/`: Astro site (server rendered) that reads that JSON.

## Run

```sh
# fetch new files and rebuild the data, hourly
go run ./cmd/evc -mirror data/mirror -archive data/archive watch

# the site
cd web
npm install
SITE_URL=https://your.domain npm run build
DATA_DIR=../data/site PORT=4321 npm start
```

`data/mirror` holds WiiLink's files and `data/archive` (optional) Nintendo's
originals, both laid out as on the server (`049/2026/1215_r.bin`,
`049/voting.bin`, `049/image/map1.bin`). `sync` only looks back 21 days
(`-days`), so seed the mirrors from an existing download for the full history.

Set `SITE_URL` at build time: canonical links, the sitemap and social images use it.

## Data

`data/site/index.json` lists every poll; `data/site/polls/<id>.json` has one
poll's full results. The site serves them at `/api/polls.json` and
`/api/polls/<id>.json`. Two-element arrays are `[first answer, second answer]`.

## Limits

- Nintendo shuffles its regional rows and identifies each by a point on the map.
  Both services publish the same maps, for 14 countries. For the other 20 the
  rows carry nothing to identify them, so only WiiLink's (which are in region
  order) can be shown.
- Chile has a map, but Nintendo's rows for it carry no points either.
- By country, Nintendo's worldwide results have votes and predictions. WiiLink's
  server writes men's and women's votes into those two fields instead, so its
  countries have no predictions.
- Interface translations have not been reviewed by native speakers.

## Credits

Region names come from [EVC-Viewer](https://github.com/WiiLink24/EVC-Viewer),
map positions from [WiiLink24/EVC](https://github.com/WiiLink24/EVC) with
corrections noted in `internal/build/positions.go`, country codes from [WiiBrew](https://wiibrew.org/wiki/Country_Codes), file formats
from [Wii-Kaitai](https://github.com/quatric/Wii-Kaitai). The Rodin NTLG fonts
are Fontworks' commercial typeface and are not included: if you are licensed to
serve them, put `rodin-DB.woff2` and `rodin-B.woff2` in `web/public/fonts/`.

## Test

```sh
go test ./...
cd web && npm test
```

## Visitor defaults

Language and country default to where the visitor's IP address is, looked up
offline (ip-location-db `geo-whois-asn-country`, CC0; refresh with `npm update`,
or point `GEOIP_DB` at another `.mmdb`). CDN country headers win. Behind a
reverse proxy, pass `X-Forwarded-For` or `X-Real-IP`. A choice made in the
header selectors always wins. The theme follows the system until the header
button picks the other one.

---

More open-source projects from [quatric software](https://quatricsoftware.com/).
