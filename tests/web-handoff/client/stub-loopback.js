// LAB ONLY (loopback variant of stub.js for run-loopback.sh): same archived
// official page and API answers, served on the unprivileged port 8443
// (the loopback runner cannot bind 443; the canonical lab is run.sh).
// LAB ONLY. Plays www.speedtest.net from the repository's own archive: the
// official page and engine bundle byte for byte, plus the archived API
// answers. Nothing in the client namespace can reach Ookla, and every attempt
// to save a result is recorded and refused.
const https = require('https'), fs = require('fs'), path = require('path'), crypto = require('crypto');
const [certs, logFile] = process.argv.slice(2);
const web = path.join(__dirname, '../../../report/evidence/v53-mandate/agent2-web/raw');
// LOOPBACK-ONLY page transform (documented): the archived page loads its
// engine bundle from the ABSOLUTE origin https://r.cdnst.net — served by
// the stub on 443 in the canonical netns lab, unreachable on the
// unprivileged 8443 port here. The ONE script tag is rewritten to the
// same origin; the bundle itself is still verified byte-exact below.
// Everything else on the page is untouched (decorative absolute asset
// URLs simply fail to load; the engine's API fetch is same-origin
// relative and unaffected).
const page = fs.readFileSync(path.join(web, 'www-homepage.html'))
  .toString()
  .replace('https://r.cdnst.net/assets/index-CdAqUtCa.js', '/assets/index-CdAqUtCa.js');
const bundle = fs.readFileSync(path.join(web, 'index-CdAqUtCa.js'));
const BUNDLE_SHA256 = '3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d';
if (crypto.createHash('sha256').update(bundle).digest('hex') !== BUNDLE_SHA256) throw new Error('archived bundle was changed');
const sdk = JSON.parse(fs.readFileSync(path.join(web, 'config-sdk-ids.json')));
const node = Object.fromEntries(sdk.servers.map(s => [String(s.id), s]));

function sdkConfig(q, userAgent) {
  // Phones choose by themselves, and would test against both servers at once.
  let servers = /Mobile/.test(userAgent) ? [node['75239']] : [node['75239'], node['16143']];
  if (q.get('server_ids')) servers = q.get('server_ids').split(',').map(id => node[id]).filter(Boolean);
  else if (q.get('search')) servers = servers.filter(s => (s.name + ' ' + s.sponsor).toLowerCase().includes(q.get('search').toLowerCase()));
  return { ...sdk, clientAuth: { token: 'x.y.z' }, servers };
}

const log = fs.createWriteStream(logFile, { flags: 'a' });
https.createServer({ key: fs.readFileSync(path.join(certs, 'leaf.key')), cert: fs.readFileSync(path.join(certs, 'www.crt')) }, (req, res) => {
  const u = new URL(req.url, 'https://' + req.headers.host), chunks = [];
  req.on('data', d => chunks.push(d));
  req.on('end', () => {
    const body = Buffer.concat(chunks);
    const send = (code, type, data) => {
      const h = { 'content-type': type, 'cache-control': 'no-store' };
      if (req.headers.origin) Object.assign(h, {
        'access-control-allow-origin': req.headers.origin, 'access-control-allow-credentials': 'true',
        'access-control-allow-methods': 'GET, POST, OPTIONS', 'access-control-allow-headers': req.headers['access-control-request-headers'] || '*',
      });
      res.writeHead(code, h).end(data);
      log.write(JSON.stringify({ t: Date.now(), host: u.hostname, method: req.method, url: req.url.slice(0, 300), code, bytes: body.length, body: body.length < 200000 ? body.toString() : undefined }) + '\n');
    };
    if (req.method === 'OPTIONS') return send(204, 'text/plain', '');
    if (/results|save/i.test(u.hostname + u.pathname)) return send(503, 'application/json', '{"error":"LAB: publishing refused"}');
    if (u.pathname === '/' || u.pathname === '/index.html') return send(200, 'text/html; charset=utf-8', page);
    if (u.pathname === '/assets/index-CdAqUtCa.js') return send(200, 'application/javascript', bundle);
    if (/^\/assets\/en-.*\.js$/.test(u.pathname)) return send(200, 'application/javascript', 'export default {};'); // locale chunk was never archived
    if (u.pathname === '/api/js/config-sdk') return send(200, 'application/json', JSON.stringify(sdkConfig(u.searchParams, req.headers['user-agent'])));
    return send(404, 'text/plain', 'not archived');
  });
}).listen(8443, '127.0.0.1', () => console.log('official page stub ready (loopback :8443), bundle sha256 ' + BUNDLE_SHA256));
