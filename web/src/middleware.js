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
  const isHttps =
    context.url.protocol === 'https:' ||
    headers.get('x-forwarded-proto')?.split(',')[0].trim().toLowerCase() === 'https';
  for (const key of ['lang', 'country']) {
    if (query.has('save') && query.has(key)) {
      context.cookies.set(key, String(locale[key]), {
        path: '/',
        maxAge: 31536000,
        sameSite: 'lax',
        httpOnly: true,
        secure: isHttps,
      });
    }
  }
  const response = await next();
  response.headers.set('X-Content-Type-Options', 'nosniff');
  response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
  response.headers.set('Permissions-Policy', 'camera=(), microphone=(), geolocation=()');
  if (response.headers.get('content-type')?.includes('text/html')) {
    const existingVary = response.headers.get('Vary');
    const varyParts = new Set(
      (existingVary ? existingVary.split(',') : []).map((v) => v.trim()).filter(Boolean),
    );
    varyParts.add('Accept-Language');
    varyParts.add('Cookie');
    response.headers.set('Vary', [...varyParts].join(', '));
    // Pages differ by visitor address, which a shared cache cannot key on.
    response.headers.set('Cache-Control', 'private, max-age=0');
    response.headers.set('X-Frame-Options', 'DENY');
    response.headers.set(
      'Content-Security-Policy',
      "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'",
    );
  }
  return response;
}
