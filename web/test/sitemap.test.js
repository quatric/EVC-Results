import { test } from 'node:test';
import assert from 'node:assert/strict';
import { entries, escapeXml } from '../src/lib/sitemap.js';

test('a poll shared by several countries gets an address for each', () => {
  const poll = (id, countries) => ({ id, countries, open: '2020-01-01T00:00:00Z', close: '2020-01-08T00:00:00Z' });
  assert.deepEqual(entries([poll(2, [1, 49]), poll(1, [94])]).map((r) => r.path), ['/', '/poll/2', '/poll/2?country=1', '/poll/2?country=49', '/poll/1']);
});
test('escapeXml escapes special XML characters', () => {
  assert.equal(escapeXml('https://example.com/?a=1&b=<"c\'>'), 'https://example.com/?a=1&amp;b=&lt;&quot;c&apos;&gt;');
});
