// LAB ONLY driver: stock Chromium + archived official page/bundle, real UI clicks.
const { chromium } = require('/opt/npm-tools/node_modules/playwright');
const fs = require('fs');
const R = process.env.RUNDIR, MODE = process.env.SEL || 'manual', WAIT = +(process.env.MAXWAIT || 75000);
const EXTRA = (process.env.CHROME_ARGS || '').split(' ').filter(Boolean);
(async () => {
  const spki = fs.readFileSync('/home/claude/lab/certs/spki.txt', 'utf8').trim();
  const b = await chromium.launch({ headless: true, executablePath: process.env.CHROME || undefined, args: [
    '--ignore-certificate-errors-spki-list=' + spki,
    '--host-resolver-rules=MAP www.speedtest.net:443 127.0.0.1:9443, MAP r.cdnst.net:443 127.0.0.1:9443, MAP speedtest.lumajangnetworks.my.id ' + (process.env.IP1 || '127.0.1.1') + ', MAP speedtest.yapsidarussalam.or.id ' + (process.env.IP0 || '127.0.1.10') + ', MAP node1.lumajangnetworks.my.id ' + (process.env.IP1 || '127.0.1.1') + ', MAP kudus.an-group.my.id ' + (process.env.IP2 || '127.0.1.2') + ', MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
    '--no-proxy-server', '--log-net-log=' + R + '/netlog.json', ...EXTRA] });
  const ctx = await b.newContext({ viewport: { width: 1280, height: 900 } });
  const p = await ctx.newPage();
  const out = { browser: b.version(), mode: MODE, console: [], req: {} };
  const cdp = await ctx.newCDPSession(p);
  await cdp.send('Network.enable', { maxTotalBufferSize: 1000000, maxResourceBufferSize: 1000000 });
  const meas = u => /:8080\//.test(u);
  cdp.on('Network.requestWillBeSent', e => {
    if (!meas(e.request.url)) return;
    const id = e.requestId; const rec = out.req[id] = out.req[id] || { hops: [] };
    if (e.redirectResponse) { const h = rec.hops[rec.hops.length - 1]; if (h) Object.assign(h, { status: e.redirectResponse.status, ip: e.redirectResponse.remoteIPAddress, proto: e.redirectResponse.protocol, redirected: true, tEnd: e.timestamp }); }
    rec.hops.push({ m: e.request.method, u: e.request.url, t: e.timestamp });
  });
  cdp.on('Network.responseReceived', e => { const r = out.req[e.requestId]; if (!r) return; const h = r.hops[r.hops.length - 1]; Object.assign(h, { status: e.response.status, ip: e.response.remoteIPAddress, port: e.response.remotePort, proto: e.response.protocol, conn: e.response.connectionId, tResp: e.timestamp }); });
  cdp.on('Network.loadingFinished', e => { const r = out.req[e.requestId]; if (r) { r.done = true; r.bytes = e.encodedDataLength; r.tEnd = e.timestamp; } });
  cdp.on('Network.loadingFailed', e => { const r = out.req[e.requestId]; if (r) { r.fail = e.errorText; r.canceled = e.canceled; r.cors = e.corsErrorStatus; r.tEnd = e.timestamp; } });
  out.ws = [];
  cdp.on('Network.webSocketCreated', e => out.ws.push({ id: e.requestId, u: e.url }));
  p.on('console', m => { const t = m.text(); if (/firebase|preload|ERR_NAME_NOT|404|Minified React/i.test(t)) return; out.console.push(m.type() + ': ' + t.slice(0, 300)); });
  p.on('pageerror', e => { const t = String(e); if (/firebase/i.test(t)) return; out.console.push('pageerror: ' + t.slice(0, 300)); });
  await p.goto('https://www.speedtest.net/', { waitUntil: 'load', timeout: 60000 });
  for (let i = 0; i < 60; i++) { const s = await p.evaluate(() => document.body.innerText); if (/Change Server/.test(s)) break; await p.waitForTimeout(500); if (i === 59) { await p.screenshot({ path: R + '/fail.png' }); console.log(s.slice(0, 600)); console.log(out.console); throw new Error('no server'); } } await p.screenshot({ path: R + '/loaded.png' }); fs.writeFileSync(R + '/dom.html', await p.content());
  if (MODE === 'manual') {
    await p.locator('text=Change Server').locator('visible=true').first().click();
    await p.waitForTimeout(800);
    const box = p.locator('input[type=text], input[type=search]').last();
    await box.fill('LUMAJANG'); await p.waitForTimeout(1500);
    await p.screenshot({ path: R + '/select.png' });
    await p.getByText('LUMAJANG NETWORKS').last().click();
    await p.waitForTimeout(1200);
  }
  await p.screenshot({ path: R + '/before.png' });
  const t0 = Date.now();
  await p.getByText('GO', { exact: true }).first().click();
  let state = '';
  const snaps = [];
  while (Date.now() - t0 < WAIT) {
    await p.waitForTimeout(500);
    const txt = await p.evaluate(() => document.body.innerText.slice(0, 700)).catch(() => '');
    if (txt !== state) { state = txt; snaps.push({ t: Date.now() - t0, txt: txt.replace(/\n+/g, ' | ').slice(0, 420) }); }
    const saved = fs.existsSync(R + '/www.log') && /"blen":[1-9][0-9]{2,}/.test(fs.readFileSync(R + '/www.log', 'utf8').split('\n').filter(l => /results|save/i.test(l)).join('\n'));
    if (saved) { await p.waitForTimeout(1500); break; }
  }
  await p.screenshot({ path: R + '/after.png' });
  out.elapsed = Date.now() - t0; out.snaps = snaps; out.final = await p.evaluate(() => document.body.innerText.slice(0, 900));
  fs.writeFileSync(R + '/session.json', JSON.stringify(out));
  await b.close();
})().catch(e => { console.error('DRIVER ERROR', e); process.exit(1); });
