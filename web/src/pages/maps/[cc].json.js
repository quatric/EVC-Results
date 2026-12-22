import { getMap } from '../../lib/data.js';

export async function GET({ params }) {
  const map = await getMap(params.cc);
  return map
    ? Response.json(map, { headers: { 'Cache-Control': 'public, max-age=86400' } })
    : new Response('not found', { status: 404 });
}
