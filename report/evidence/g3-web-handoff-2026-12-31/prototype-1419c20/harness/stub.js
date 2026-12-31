// LAB ONLY. Serves the ARCHIVED official page + ARCHIVED official bundle
// (byte-identical, sha256 checked) with archived API answers, so that the
// unmodified official web engine can be exercised with NO contact to any
// Ookla host. Every save/publish call is refused here.
const https = require('https'), fs = require('fs'), path = require('path'), crypto = require('crypto'), url = require('url');
const RAW = '/home/claude/smahud/speedtestserverswarm/report/evidence/v53-mandate/agent2-web/raw/';
const CERT = '/home/claude/lab/certs/';
const LOG = process.env.WWWLOG || '/home/claude/lab/runs/www.log';
const html = fs.readFileSync(RAW + 'www-homepage.html');
const bundle = fs.readFileSync(RAW + 'index-CdAqUtCa.js');
const sha = crypto.createHash('sha256').update(bundle).digest('hex');
if (sha !== '3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d') { console.error('bundle digest mismatch'); process.exit(1); }
const ids = JSON.parse(fs.readFileSync(RAW + 'config-sdk-ids.json'));
// order: 75239 first so that the "nearest" list is deterministic
const by = Object.fromEntries(ids.servers.map(s => [s.id, s]));
const log = fs.createWriteStream(LOG, { flags: 'a' });
function cors(req) { const o = req.headers.origin; return o ? { 'access-control-allow-origin': o, 'access-control-allow-credentials': 'true', 'access-control-allow-headers': req.headers['access-control-request-headers'] || '*', 'access-control-allow-methods': 'GET,POST,OPTIONS' } : {}; }
https.createServer({ key: fs.readFileSync(CERT + 'leaf.key'), cert: fs.readFileSync(CERT + 'www.crt') }, (req, res) => {
  const u = url.parse(req.url, true), host = (req.headers.host || '').split(':')[0];
  let body = [];
  req.on('data', d => body.push(d));
  req.on('end', () => {
    const b = Buffer.concat(body);
    const send = (code, type, data, extra) => { res.writeHead(code, Object.assign({ 'content-type': type, 'cache-control': 'no-store' }, cors(req), extra || {})); res.end(data); log.write(JSON.stringify({ t: Date.now(), host, m: req.method, u: req.url.slice(0, 300), code, blen: b.length, body: b.length < 200000 ? b.toString('utf8') : undefined }) + '\n'); };
    if (req.method === 'OPTIONS') return send(204, 'text/plain', '');
    if (host === 'www.speedtest.net' && (u.pathname === '/' || u.pathname === '/index.html')) return send(200, 'text/html; charset=utf-8', html);
    if (u.pathname === '/assets/index-CdAqUtCa.js') return send(200, 'application/javascript', bundle);
    if (/^\/assets\/en-.*\.js$/.test(u.pathname)) return send(200, 'application/javascript', 'export default {};'); // locale chunk was not archived: stub
    if (u.pathname === '/api/js/config-sdk') {
      const out = JSON.parse(JSON.stringify(ids));
      out.clientAuth = { token: 'x.y.z' };
      let list = [by['75239'], by['16143']];
      if (u.query.server_ids) list = String(u.query.server_ids).split(',').map(i => by[i]).filter(Boolean);
      else if (u.query.search) list = list.filter(s => (s.name + ' ' + s.sponsor).toLowerCase().includes(String(u.query.search).toLowerCase()));
      out.servers = list;
      return send(200, 'application/json', JSON.stringify(out));
    }
    if (/results|save/i.test(u.pathname)) return send(503, 'application/json', '{"error":"LAB: publishing refused"}');
    return send(404, 'text/plain', 'lab stub: not archived');
  });
}).listen(9443, '127.0.0.1', () => console.log('www stub on 127.0.0.1:9443 bundle sha256', sha));
