import countries from '../assets/countries.json';
import regions from '../assets/regions.json';

export const LANGS = {
  en: 'English', ja: '日本語', de: 'Deutsch', fr: 'Français', es: 'Español',
  it: 'Italiano', nl: 'Nederlands', pt: 'Português',
};

// ISO 3166 codes for the Wii's country names, found by matching English names.
const names = new Intl.DisplayNames(['en'], { type: 'region' });
const byName = new Map();
const letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
for (const a of letters) {
  for (const b of letters) {
    const name = names.of(a + b);
    // Retired codes (DD for Germany) canonicalise to their successor; skip them.
    const current = Intl.getCanonicalLocales(`und-${a}${b}`)[0] === `und-${a}${b}`;
    if (current && name && name !== a + b && !byName.has(plain(name))) byName.set(plain(name), a + b);
  }
}
function plain(s) {
  return s.normalize('NFD').replace(/\p{M}/gu, '').replace(/&/g, 'and').replace(/\bSt\./g, 'Saint').toLowerCase();
}
const overrides = { 'United Kingdom': 'GB', 'United States': 'US', 'South Korea': 'KR', 'Hong Kong': 'HK', Russia: 'RU' };

export const isoOf = (code) => overrides[countries[code]] ?? byName.get(plain(countries[code] ?? '')) ?? null;

export function countryName(code, lang = 'en') {
  const iso = isoOf(code);
  if (iso) return new Intl.DisplayNames([lang], { type: 'region' }).of(iso).replace(/\u2019/g, "'");
  return countries[code] ?? `#${code}`;
}

export const flag = (code) =>
  isoOf(code)?.replace(/./g, (c) => String.fromCodePoint(0x1f1a5 + c.charCodeAt(0))) ?? '';

export function regionName(code, id, lang) {
  const row = regions[code]?.[id];
  return (row?.[lang === 'ja' ? 'jp' : lang] || row?.en || `#${id}`).replace(/\u2019/g, "'");
}

export const pad = (code) => String(code).padStart(3, '0');

const homeCountry = { ja: 'JP', en: 'US', de: 'DE', fr: 'FR', es: 'ES', it: 'IT', nl: 'NL', pt: 'BR' };

// Site languages spoken where a visitor is. The browser chooses among several.
const spoken = {
  JP: ['ja'], DE: ['de'], AT: ['de'], CH: ['de', 'fr', 'it'], LI: ['de'], FR: ['fr'], MC: ['fr'],
  BE: ['nl', 'fr', 'de'], LU: ['fr', 'de'], NL: ['nl'], IT: ['it'], SM: ['it'], PT: ['pt'], BR: ['pt'],
  CA: ['en', 'fr'], US: ['en', 'es'], GB: ['en'], IE: ['en'], AU: ['en'], NZ: ['en'],
  ...Object.fromEntries('ES MX AR BO CL CO CR CU DO EC GT HN NI PA PE PR PY SV UY VE'.split(' ').map((c) => [c, ['es']])),
};

/**
 * Choose language and country: an explicit choice (query, then cookie), else
 * where the visitor's IP address is, else what the browser asks for.
 */
export function detect({ query, cookies, headers, geo }, available) {
  const accepted = (headers.get('accept-language') ?? '')
    .split(',')
    .map((part, idx) => {
      const [tag, ...rest] = part.trim().split(';');
      const qParam = rest.find((p) => p.trim().toLowerCase().startsWith('q='));
      const q = qParam ? Number(qParam.split('=')[1]) : 1;
      return { tag: tag.trim(), q: Number.isFinite(q) && q <= 1 ? q : 0, idx };
    })
    .filter((entry) => entry.tag && entry.q > 0)
    .sort((a, b) => b.q - a.q || a.idx - b.idx)
    .map((entry) => entry.tag);
  const supported = (l) => Object.hasOwn(LANGS, l);
  const browser = accepted.map((t) => t.slice(0, 2).toLowerCase()).filter(supported);
  const local = Object.hasOwn(spoken, geo ?? '') ? spoken[geo] : null;
  const lang =
    [query.get('lang'), cookies.get('lang')?.value].find((l) => l && supported(l)) ??
    (local ? (browser.find((l) => local.includes(l)) ?? local[0]) : browser[0]) ??
    'en';

  const byIso = new Map(available.map((code) => [isoOf(code), code]));
  const chosen = [query.get('country'), cookies.get('country')?.value]
    .filter((v) => v !== null && v !== undefined && v !== '')
    .map(Number)
    .find((code) => available.includes(code));
  const guesses = [
    geo,
    ...accepted.map((t) => t.split('-').slice(1).find((p) => p.length === 2)?.toUpperCase()),
    homeCountry[lang],
  ];
  const country = chosen ?? byIso.get(guesses.find((iso) => byIso.has(iso))) ?? (available.includes(49) ? 49 : available[0]);
  return { lang, country };
}

/** A poll's text in the wanted language, falling back to English or whatever exists. */
export const textFor = (poll, lang) => poll.text?.[lang] ?? poll.text?.en ?? Object.values(poll.text ?? {})[0];

/** The language textFor() actually gives, so the page can label it. */
export const textLang = (poll, lang) => (poll.text?.[lang] ? lang : poll.text?.en ? 'en' : Object.keys(poll.text ?? {})[0]);

/**
 * Drop search repeats: one round often put the same question to several groups
 * of countries as separate polls. The visitor's country's copy is kept when
 * there is one. The same words more than a week apart are a new vote.
 * The polls must be in date order.
 */
export function unrepeated(polls, lang, country) {
  const kept = [];
  const last = new Map();
  for (const poll of polls) {
    const text = textFor(poll, lang);
    if (!text) {
      kept.push(poll);
      continue;
    }
    const { q, a, b } = text;
    const key = `${poll.worldwide}|${[q, a, b].map((v) => (v ?? '').toLowerCase().replace(/[^\p{L}\p{N}]/gu, '')).join('|')}`;
    const i = last.get(key);
    if (i !== undefined && Math.abs(Date.parse(poll.open) - Date.parse(kept[i].open)) <= 7 * 86400000) {
      if (poll.countries?.includes(country) && !kept[i].countries?.includes(country)) kept[i] = poll;
    } else {
      last.set(key, kept.push(poll) - 1);
    }
  }
  return kept;
}
