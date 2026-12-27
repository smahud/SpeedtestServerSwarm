// E-A v2 (auditor MAJOR-2 fix): archive CDP per-request results to JSON file.
const { chromium } = require('playwright-core');
const fs = require('fs');
const OUT = process.argv[2] || 'ea_run';
(async () => {
  const browser = await chromium.launch({ args: ['--no-sandbox'] });
  const page = await browser.newPage();
  const cdp = await page.context().newCDPSession(page);
  const ipLog = [];
  await cdp.send('Network.enable');
  cdp.on('Network.responseReceived', (ev) => {
    ipLog.push({ url: ev.response.url, ip: ev.response.remoteIPAddress || '?' });
  });
  const html = `<!doctype html><html><body><script>
    window.done = false;
    const N = 24;
    const jobs = Array.from({length: N}, (_, i) =>
      fetch('http://speedtest.lumajangnetworks.my.id:8080/dl' + i + '?nc=' + Math.random(), { cache: 'no-store' })
        .then(r => r.arrayBuffer()).then(b => window['sz' + i] = b.byteLength));
    Promise.all(jobs).then(() => { window.done = true; });
  </script></body></html>`;
  await page.setContent(html);
  await page.waitForFunction('window.done === true', null, { timeout: 60000 });
  await new Promise(r => setTimeout(r, 500));
  fs.writeFileSync(OUT + '_cdp.json', JSON.stringify(ipLog, null, 1));
  const dist = {};
  for (const e of ipLog) dist[e.ip] = (dist[e.ip] || 0) + 1;
  console.log(OUT, 'distinct:', Object.keys(dist).join(','), 'counts:', JSON.stringify(dist));
  await browser.close();
})().catch(e => { console.error('FAIL:', e.message.split('\n')[0]); process.exit(1); });
