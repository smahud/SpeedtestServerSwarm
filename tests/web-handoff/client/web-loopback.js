// LAB ONLY (loopback variant of web.js for run-loopback.sh): drives a stock
// browser through the official page the way a person would, on ONE machine
// (all "nodes" are loopback aliases — the mechanism reproduction; the
// canonical multi-machine lab is tests/web-handoff/run.sh, which needs root
// netns/tun and is the authority for physical separation evidence).
// Differences from web.js: the page is served on https://www.speedtest.net:8443
// (unprivileged port; the loopback runner cannot bind 443), and Chromium
// adds --no-sandbox (the runner executes inside a user namespace).
// usage: web-loopback.js <client> <run dir> <certs dir>
const pw = require('playwright'), fs = require('fs'), path = require('path');
const [client, dir, certs] = process.argv.slice(2);
const read = f => fs.readFileSync(path.join(certs, f), 'utf8').trim();
const engine = { chromium: 'chromium', edge: 'chromium', mobile: 'chromium', firefox: 'firefox', webkit: 'webkit' }[client];

(async () => {
  // Chromium does not read the lab CA from /etc, so it gets the lab key pin;
  // unlike "ignore errors" this keeps the connection rules (HTTP/2 reuse
  // across hostnames) of a normally trusted certificate.
  const args = engine === 'chromium' ? ['--ignore-certificate-errors-spki-list=' + read('spki.txt'), '--no-proxy-server', '--no-sandbox'] : [];
  const browser = await pw[engine].launch({ headless: true, args });
  const major = browser.version().split('.')[0];
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 }, ignoreHTTPSErrors: engine !== 'chromium',
    ...(client === 'edge' && { userAgent: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/${major}.0.0.0 Safari/537.36 Edg/${major}.0.0.0` }),
    ...(client === 'mobile' && { ...pw.devices['Pixel 7'], userAgent: `Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/${major}.0.0.0 Mobile Safari/537.36` }),
  });
  const page = await context.newPage();
  const out = { client, browser: browser.version(), userAgent: '', requests: {}, sockets: [], console: [], screens: [] };
  const count = key => { out.requests[key] = (out.requests[key] || 0) + 1; };
  page.on('response', async r => {
    const u = new URL(r.url());
    if (u.port !== '8080' || !/^\/(download|upload)$/.test(u.pathname)) return;
    const addr = await r.serverAddr().catch(() => null);
    count(`${r.request().method()} ${u.hostname}${u.pathname} -> ${r.status()} from ${addr ? addr.ipAddress : '?'}`);
  });
  page.on('requestfailed', r => {
    const u = new URL(r.url());
    if (u.port === '8080') count(`${r.method()} ${u.hostname}${u.pathname} -> failed: ${r.failure() && r.failure().errorText}`);
  });
  page.on('websocket', s => out.sockets.push(s.url().split('?')[0]));
  const note = t => { if (/8080|CORS|Access-Control/i.test(t) && out.console.length < 40) out.console.push(t.slice(0, 300)); };
  page.on('console', m => note(m.type() + ': ' + m.text()));
  page.on('pageerror', e => note('pageerror: ' + e));

  const shot = n => page.screenshot({ path: path.join(dir, n + '.png') }).catch(() => {});
  try {
    await page.goto('https://www.speedtest.net:8443/', { waitUntil: 'load', timeout: 60000 });
    out.userAgent = await page.evaluate(() => navigator.userAgent);
    if (client === 'mobile') { // the phone layout has no server picker: decline the app, keep the automatic choice
      await page.getByText(/pretest-ad.*skip/).first().click({ timeout: 40000 });
    } else {
      await page.getByText('Change Server').filter({ visible: true }).first().click({ timeout: 40000 });
      await page.getByPlaceholder('Search').last().fill('LUMAJANG');
      await page.locator('[role=button]', { hasText: 'LUMAJANG NETWORKS' }).last().click();
    }
    await page.waitForTimeout(1200);
    await shot('before');
    const start = Date.now();
    const go = page.getByText('GO', { exact: true }).first();
    if (client === 'mobile') await go.evaluate(e => e.click()); // the header covers it: the archive has no style sheet
    else await go.click();
    const saved = () => fs.readFileSync(path.join(dir, 'www.log'), 'utf8').split('\n').some(l => l && /results|save/i.test(JSON.parse(l).url) && JSON.parse(l).bytes > 100);
    let last = '';
    while (Date.now() - start < 90000 && !saved()) {
      await page.waitForTimeout(500);
      const text = (await page.evaluate(() => document.body.innerText).catch(() => '')).replace(/\n+/g, ' | ').slice(0, 400);
      if (text !== last) out.screens.push({ ms: Date.now() - start, text: last = text });
    }
    await page.waitForTimeout(1500);
    out.finished = saved();
  } catch (e) { out.error = String(e).slice(0, 600); }
  await shot('after');
  fs.writeFileSync(path.join(dir, 'client.json'), JSON.stringify(out, null, 1));
  await browser.close();
  process.exit(out.finished ? 0 : 1);
})();
