import { test } from 'node:test';
import assert from 'node:assert/strict';
import { author } from '../src/lib/channel.js';

test('the opening day decides who wrote a poll', () => {
  assert.equal(author('2007-02-01T02:00:00Z'), 'Nintendo');
  assert.equal(author('2013-06-27T23:00:00Z'), 'Nintendo');
  assert.equal(author('2013-06-28T00:00:00Z'), 'RiiConnect24');
  assert.equal(author('2023-12-29T23:00:00Z'), 'RiiConnect24');
  assert.equal(author('2023-12-30T00:00:00Z'), 'WiiLink');
});
