import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { BlockList, isIP } from 'node:net';
import { Reader } from 'mmdb-lib';

// Offline lookup, so visitor addresses are never sent to another service.
// Database: ip-location-db geo-whois-asn-country (CC0). GEOIP_DB overrides it.
let reader;
function database() {
  if (reader === undefined) {
    try {
      const file =
        process.env.GEOIP_DB ??
        createRequire(import.meta.url).resolve('@ip-location-db/geo-whois-asn-country-mmdb/geo-whois-asn-country.mmdb');
      reader = new Reader(readFileSync(file));
    } catch (error) {
      console.warn(`IP country lookup is off: ${error.message}`);
      reader = null;
    }
  }
  return reader;
}

// The database puts a country on some of these, so rule them out first.
const local = new BlockList();
for (const [net, bits] of [['0.0.0.0', 8], ['10.0.0.0', 8], ['100.64.0.0', 10], ['127.0.0.0', 8], ['169.254.0.0', 16], ['172.16.0.0', 12], ['192.168.0.0', 16]])
  local.addSubnet(net, bits);
for (const [net, bits] of [['::', 127], ['fc00::', 7], ['fe80::', 10]]) local.addSubnet(net, bits, 'ipv6');

function lookup(ip) {
  const family = isIP(ip);
  if (!family || local.check(ip, `ipv${family}`)) return null;
  try {
    const record = database()?.get(ip);
    return record?.country_code ?? record?.country?.iso_code ?? null;
  } catch {
    return null;
  }
}

/**
 * ISO country of the visitor: a CDN's header if there is one, else the first
 * proxy or socket address the database knows. Private addresses give null.
 */
export function geoCountry(headers, clientAddress) {
  for (const name of ['cf-ipcountry', 'x-vercel-ip-country', 'cloudfront-viewer-country']) {
    const code = headers.get(name)?.trim().toUpperCase();
    if (/^[A-Z]{2}$/.test(code ?? '') && code !== 'XX') return code;
  }
  const addresses = [
    headers.get('cf-connecting-ip'),
    headers.get('x-real-ip'),
    ...(headers.get('x-forwarded-for')?.split(',') ?? []),
    clientAddress,
  ];
  for (const address of addresses) {
    const code = address && lookup(address.trim());
    if (code) return code;
  }
  return null;
}
