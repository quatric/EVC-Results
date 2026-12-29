import { getIndex } from '../lib/data.js';
import { entries, escapeXml, xml, PER_FILE } from '../lib/sitemap.js';

export async function GET({ site, url }) {
  const base = (site ?? url).origin;
  const { polls } = await getIndex();
  const files = Math.ceil(entries(polls).length / PER_FILE);
  const rows = Array.from({ length: files }, (_, i) => `<sitemap><loc>${escapeXml(`${base}/sitemaps/${i + 1}.xml`)}</loc></sitemap>`);
  return xml(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${rows.join('')}</sitemapindex>`);
}
