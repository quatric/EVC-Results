import { test } from 'node:test';
import assert from 'node:assert/strict';
import { split, shade } from '../src/lib/channel.js';

test('first side rounds down, second takes the rest', () => {
  assert.deepEqual(split(1, 2), [333, 667]);
  assert.deepEqual(split(2, 1), [666, 334]);
});
test('no votes reads even', () => assert.deepEqual(split(0, 0), [500, 500]));
test('unequal sides never read 50/50', () => {
  assert.deepEqual(split(10001, 10000), [501, 499]);
  assert.deepEqual(split(10000, 10001), [499, 501]);
});
test('a side with votes never reads 0', () => {
  assert.deepEqual(split(100000, 1), [999, 1]);
  assert.deepEqual(split(1, 100000), [1, 999]);
  assert.deepEqual(split(5, 0), [1000, 0]);
});
test('shades follow the channel thresholds', () => {
  assert.equal(shade(8, 2), '#cc1dd8');
  assert.equal(shade(5, 5), '#e6e6e6');
  assert.equal(shade(2, 8), '#70cf37');
});
