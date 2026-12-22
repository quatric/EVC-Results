import { getPoll } from '../../../lib/data.js';

export async function GET({ params }) {
  const poll = await getPoll(params.id);
  return poll
    ? Response.json(poll, { headers: { 'Access-Control-Allow-Origin': '*' } })
    : Response.json({ error: 'not found' }, { status: 404 });
}
