import { getIndex } from '../../lib/data.js';

export async function GET() {
  return Response.json(await getIndex(), { headers: { 'Access-Control-Allow-Origin': '*' } });
}
