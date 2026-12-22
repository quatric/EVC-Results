export function GET({ site, url }) {
  return new Response(`User-agent: *\nAllow: /\n\nSitemap: ${(site ?? url).origin}/sitemap.xml\n`);
}
