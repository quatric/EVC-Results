import { getIndex } from './lib/data.js';
import { detect } from './lib/locale.js';
import { geoCountry } from './lib/geo.js';

export async function onRequest(context, next) {
  const index = await getIndex();
  const query = context.url.searchParams;
  const { headers } = context.request;
  const geo = geoCountry(headers, context.clientAddress);
  const locale = detect({ query, cookies: context.cookies, headers, geo }, index.countries);
  context.locals.lang = locale.lang;
  context.locals.country = locale.country;
  for (const key of ['lang', 'country']) {
    if (query.has('save') && query.has(key)) {
      context.cookies.set(key, String(locale[key]), { path: '/', maxAge: 31536000, sameSite: 'lax' });
    }
  }
  const response = await next();
  if (response.headers.get('content-type')?.includes('text/html')) {
    response.headers.set('Vary', 'Accept-Language, Cookie');
    // Pages differ by visitor address, which a shared cache cannot key on.
    response.headers.set('Cache-Control', 'private, max-age=0');
    response.headers.set('X-Content-Type-Options', 'nosniff');
    response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
  }
  return response;
}
