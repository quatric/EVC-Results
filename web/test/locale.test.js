import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

// locale.js imports JSON the way the bundler allows; give Node the attribute.
const source = readFileSync(new URL('../src/lib/locale.js', import.meta.url), 'utf8').replace(
  /import (\w+) from '\.\.\/assets\/(\w+)\.json';/g,
  (_, name, file) => `const ${name} = ${readFileSync(new URL(`../src/assets/${file}.json`, import.meta.url), 'utf8')};`,
);
const { detect, isoOf, textLang, unrepeated } = await import(`data:text/javascript,${encodeURIComponent(source)}`);

const available = [1, 10, 16, 18, 20, 21, 22, 25, 30, 36, 40, 42, 49, 52, 65, 66, 67, 74, 76, 77, 78, 79, 82, 83, 88, 94, 95, 96, 98, 105, 107, 108, 110];
const request = (accept, query = '', cookies = {}, geo = null) => ({
  geo,
  query: new URLSearchParams(query),
  cookies: { get: (k) => (cookies[k] ? { value: cookies[k] } : undefined) },
  headers: new Headers({ 'accept-language': accept }),
});

test('every country with data has an ISO code', () => {
  assert.deepEqual(available.filter((c) => !isoOf(c)), []);
});
test('detects from the browser', () => {
  assert.deepEqual(detect(request('de-DE,de;q=0.9'), available), { lang: 'de', country: 78 });
  assert.deepEqual(detect(request('ja'), available), { lang: 'ja', country: 1 });
});
test('explicit choice beats cookie beats browser', () => {
  assert.deepEqual(detect(request('de-DE', 'country=110&lang=fr', { country: '1' }), available), { lang: 'fr', country: 110 });
  assert.deepEqual(detect(request('de-DE', '', { country: '1' }), available), { lang: 'de', country: 1 });
});
test('unknown values fall back', () => {
  assert.deepEqual(detect(request('xx', 'country=999&lang=__proto__'), available), { lang: 'en', country: 49 });
});
test('the IP country sets language and country, ahead of the browser', () => {
  assert.deepEqual(detect(request('en-US', '', {}, 'JP'), available), { lang: 'ja', country: 1 });
  assert.deepEqual(detect(request('fr-FR', '', {}, 'CA'), available), { lang: 'fr', country: 18 });
  assert.deepEqual(detect(request('ja', '', {}, 'CA'), available), { lang: 'en', country: 18 });
});
test('a saved choice beats the IP country', () => {
  assert.deepEqual(detect(request('en', '', { country: '1', lang: 'it' }, 'DE'), available), { lang: 'it', country: 1 });
});
test('an unlisted IP country keeps the browser language', () => {
  assert.deepEqual(detect(request('de-DE', '', {}, 'SE'), available).lang, 'de');
});
test('the text is labelled with the language it is really in', () => {
  assert.equal(textLang({ text: { en: {}, ja: {} } }, 'ja'), 'ja');
  assert.equal(textLang({ text: { en: {}, ja: {} } }, 'de'), 'en');
  assert.equal(textLang({ text: { nl: {} } }, 'en'), 'nl');
});
test('a browser region after a script subtag still picks the country', () => {
  const got = detect({ query: new URLSearchParams(), cookies: { get() {} }, headers: new Headers({ 'accept-language': 'zh-Hant-JP' }) }, [1, 49]);
  assert.equal(got.country, 1);
});

test('search drops the same round asked of other countries', () => {
  const poll = (id, open, countries, q = 'Jam?') => ({ id, open, countries, worldwide: false, text: { en: { q, a: 'Yes', b: 'No' } } });
  const polls = [poll(1, '2010-09-07', [1]), poll(2, '2010-09-06', [49], 'jam ?'), poll(3, '2010-09-06', [2]), poll(4, '2012-01-01', [1])];
  assert.deepEqual(unrepeated(polls, 'en', 49).map((p) => p.id), [2, 4]);
});
test('respects Accept-Language quality weights and ignores q=0', () => {
  assert.equal(detect(request('fr;q=0.5,de;q=0.9'), available).lang, 'de');
  assert.equal(detect(request('fr;q=0,es;q=0.8'), available).lang, 'es');
});
test('unrepeated tolerates polls with empty text', () => {
  const polls = [{ id: 1, open: '2020-01-01', countries: [49], worldwide: false, text: {} }];
  assert.deepEqual(unrepeated(polls, 'en', 49).map((p) => p.id), [1]);
});
test('Accept-Language handles uppercase Q and rejects q > 1', () => {
  assert.equal(detect(request('fr;Q=0.5,de;Q=0.9'), available).lang, 'de');
  assert.equal(detect(request('fr;q=2.0,es;q=0.5'), available).lang, 'es');
});
test('unrepeated tolerates missing answer fields', () => {
  const polls = [{ id: 1, open: '2020-01-01', countries: [49], worldwide: false, text: { en: { q: 'Test?' } } }];
  assert.deepEqual(unrepeated(polls, 'en', 49).map((p) => p.id), [1]);
});
