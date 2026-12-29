// Reads the JSON written by the Go tool, reloading a file when it changes.
import { readFile, stat } from 'node:fs/promises';
import path from 'node:path';

const root = path.resolve(process.env.DATA_DIR || '../data/site');
const cache = new Map();

async function load(file) {
  const full = path.resolve(root, file);
  if (!full.startsWith(root + path.sep)) return null;
  let info;
  try {
    info = await stat(full);
  } catch {
    return null;
  }
  const hit = cache.get(full);
  if (hit?.mtime === info.mtimeMs) return hit.value;
  let value;
  try {
    value = JSON.parse(await readFile(full, 'utf8'));
  } catch {
    return hit?.value ?? null;
  }
  if (cache.size > 500) cache.delete(cache.keys().next().value);
  cache.set(full, { mtime: info.mtimeMs, value });
  return value;
}

export const getIndex = async () =>
  (await load('index.json')) ?? { generated: null, countries: [], maps: [], polls: [] };
export const getPoll = (id) => (/^\d{1,10}$/.test(id) ? load(`polls/${id}.json`) : null);
export const getMap = (cc) => (/^\d{3}$/.test(cc) ? load(`maps/${cc}.json`) : null);
