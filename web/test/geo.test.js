import { test } from 'node:test';
import assert from 'node:assert/strict';
import { geoCountry } from '../src/lib/geo.js';

const headers = (h = {}) => new Headers(h);

test('looks up public addresses offline', () => {
  assert.equal(geoCountry(headers(), '8.8.8.8'), 'US');
  assert.equal(geoCountry(headers({ 'x-forwarded-for': '193.0.6.139, 10.0.0.1' }), '127.0.0.1'), 'NL');
});
test('prefers a CDN country header', () => {
  assert.equal(geoCountry(headers({ 'cf-ipcountry': 'JP' }), '8.8.8.8'), 'JP');
  assert.equal(geoCountry(headers({ 'cf-ipcountry': ' jp ' }), '8.8.8.8'), 'JP');
});
test('private, missing and junk addresses give nothing', () => {
  for (const ip of ['127.0.0.1', '::1', '192.168.1.5', 'junk', undefined]) assert.equal(geoCountry(headers(), ip), null);
});
