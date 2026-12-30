import { getIndex } from '../lib/data.js';

export async function GET({ site, url }) {
  const base = (site ?? url).origin;
  const { polls, countries, generated } = await getIndex();
  const recent = polls.filter((p) => p.text?.en && Date.parse(p.close) < Date.now()).slice(0, 25);
  const body = `# Everybody Votes Channel Results

> Unofficial archive of polls and results from the Wii's Everybody Votes Channel: Nintendo's original service (2007-2013) and WiiLink's revival. Not affiliated with Nintendo or WiiLink.

${polls.length} polls across ${countries.length} countries. Data last built ${generated}.

## Data
- [All polls](${base}/api/polls.json): id, category, dates, question text by language, countries, worldwide totals
- One poll: ${base}/api/polls/{id}.json: national votes by gender and region, predictions, worldwide results by country
- One country's page of a shared national poll: ${base}/poll/{id}?country={Wii country code}
- [Sitemap](${base}/sitemap.xml)

## Reading the data
- Two-element arrays are [first answer, second answer].
- "predictions" counts what people expected the majority to choose.
- "subgenre": the second category byte, numbered across genres (0-3, 4-5, 6-7, 8-9, 10)
- "genre": 0 thoughts, 1 personality, 2 surroundings, 3 experience, 4 knowledge.
- "regions" is keyed by Wii region ID.

## Recent polls
${recent.map((p) => `- [${p.text.en.q.replace(/\s+/g, ' ')}](${base}/poll/${p.id}): ${p.text.en.a} or ${p.text.en.b}`).join('\n')}
`;
  return new Response(body, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
}
