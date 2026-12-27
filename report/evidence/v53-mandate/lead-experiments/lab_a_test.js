// E-A: raw fetch spreading test. Loads a local page that issues 24 parallel fetches
// to the multi-A-overridden operator hostname, then dumps per-connection server log.
const { chromium } = require('playwright-core');

(async () => {
  const browser = await chromium.launch({ args: ['--no-sandbox', '--ignore-certificate-errors'] });
  const page = await browser.newPage();

  const cdp = await page.context().newCDPSession(page);
  const ipLog = [];
  await cdp.send('Network.enable');
  cdp.on('Network.responseReceived', (ev) => {
    const ip = ev.response.remoteIPAddress || '?';
    const url = ev.response.url.slice(0, 90);
    ipLog.push({ url, ip });
  });

  const html = `<!doctype html><html><body><script>
    window.done = false; window.results = [];
    const N = 24;
    const jobs = Array.from({length: N}, (_, i) =>
      fetch('http://speedtest.lumajangnetworks.my.id:8080/dl' + i + '?nc=' + Math.random(),
            { cache: 'no-store' })
        .then(r => r.arrayBuffer())
        .then(b => window.results.push([i, b.byteLength])));
    Promise.all(jobs).then(() => { window.done = true; });
  </script></body></html>`;
  await page.setContent(html);
  await page.waitForFunction('window.done === true', null, { timeout: 60000 });
  console.log('fetches complete');
  await new Promise(r => setTimeout(r, 500));
  console.log('CDP per-request IPs:');
  for (const e of ipLog) console.log(' ', e.ip.padEnd(12), e.url);
  console.log('distinct IPs:', [...new Set(ipLog.map(e => e.ip))].join(','));
  await browser.close();
})().catch(e => { console.error('FAIL:', e.message.split('\n')[0]); process.exit(1); });
