// The channel's own arithmetic, ported from its code so the site shows the same figures.

/**
 * Split two tallies into tenths of a percent. The first side is rounded down and
 * the second takes the rest (so it is rounded up). Unequal sides never read
 * 50/50, and a side with any votes never reads 0.
 */
export function split(a, b) {
  if (a === 0 && b === 0) return [500, 500];
  let x = a < 4_000_000 ? Math.floor((a * 1000) / (a + b)) : Math.floor(a / Math.floor((a + b) / 1000));
  let y = 1000 - x;
  if (x === 500 && y === 500 && a !== b) [x, y] = b < a ? [501, 499] : [499, 501];
  if (x === 1000 && y === 0 && b !== 0) [x, y] = [999, 1];
  if (x === 0 && y === 1000 && a !== 0) [x, y] = [1, 999];
  return [x, y];
}

export const percent = (permille) => `${(permille / 10).toFixed(1)}%`;

/** Map colour for one region, with the channel's thresholds and glossier shades. */
export function shade(a, b) {
  const p = a + b === 0 ? 0 : Math.floor((a * 1000) / (a + b));
  const steps = [
    [800, '#cc1dd8'], [700, '#f33bf9'], [600, '#f45cf9'], [510, '#f68af9'], [501, '#fbc6fc'],
    [500, '#e6e6e6'], [491, '#c9fdbd'], [401, '#8bf972'], [301, '#86ed6d'], [201, '#7cdb64'],
  ];
  return steps.find(([low]) => p >= low)?.[1] ?? '#70cf37';
}

/** Who wrote a poll, from the day (UTC) it opened. */
export function author(open) {
  const day = open.slice(0, 10);
  if (day < '2013-06-28') return 'Nintendo';
  return day <= '2023-12-29' ? 'RiiConnect24' : 'WiiLink';
}
