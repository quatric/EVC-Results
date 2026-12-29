import { getIndex } from '../../lib/data.js';
import { entries, escapeXml, xml, PER_FILE } from '../../lib/sitemap.js';

export async function GET({ site, url, params }) {
  const base = (site ?? url).origin;
  const { polls } = await getIndex();
  const n = Number(params.n);
  const part = Number.isInteger(n) && n > 0 ? entries(polls).slice((n - 1) * PER_FILE, n * PER_FILE) : [];
  if (!part.length) return new Response('Not found', { status: 404 });
  const rows = part.map((r) => `<url><loc>${escapeXml(`${base}${r.path}`)}</loc>${r.lastmod ? `<lastmod>${escapeXml(r.lastmod)}</lastmod>` : ''}</url>`);
  return xml(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${rows.join('')}</urlset>`);
}
