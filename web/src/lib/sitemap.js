// Sitemaps hold 50,000 addresses at most, and countries push the total past one.
export const PER_FILE = 45000;

/** Every indexable address: the home page, each poll, and each country of a shared poll. */
export function entries(polls, now = new Date().toISOString()) {
  const rows = [{ path: '/' }];
  for (const p of polls) {
    const lastmod = (p.close > now ? p.open : p.close).slice(0, 10);
    rows.push({ path: `/poll/${p.id}`, lastmod });
    if (p.countries.length > 1) for (const c of p.countries) rows.push({ path: `/poll/${p.id}?country=${c}`, lastmod });
  }
  return rows;
}

export const escapeXml = (s) =>
  String(s)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');

export const xml = (body) =>
  new Response(`<?xml version="1.0" encoding="UTF-8"?>\n${body}`, { headers: { 'Content-Type': 'application/xml' } });
