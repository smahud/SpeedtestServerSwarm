const { chromium } = require('playwright-core');
(async () => {
  const browser = await chromium.launch({ args: ['--no-sandbox'] });
  const page = await browser.newPage();
  page.on('console', m => console.log('CONSOLE:', m.text()));
  page.on('requestfailed', r => console.log('REQFAIL:', r.url().slice(-22), r.failure() && r.failure().errorText));
  page.on('pageerror', e => console.log('PAGEERROR:', String(e).slice(0, 120)));
  const cdp = await page.context().newCDPSession(page);
  const ipLog = [];
  await cdp.send('Network.enable');
  cdp.on('Network.responseReceived', (ev) => {
    ipLog.push({ path: ev.response.url.split('/').pop().split('?')[0], ip: ev.response.remoteIPAddress || '?' });
  });
  const html = `<!doctype html><html><body><script>
    console.log('PAGE START');
    window.wavenum = 0;
    async function wave(k) {
      const jobs = Array.from({length: 4}, (_, i) =>
        fetch('http://labtest.example:8080/w' + k + 'i' + i + '?nc=' + Math.random(),
              { cache: 'no-store' }).then(r => r.arrayBuffer()));
      await Promise.all(jobs);
    }
    (async () => {
      try {
        for (let k = 0; k < 16; k++) {
          await wave(k);
          console.log('WAVE ' + k + ' OK');
          window.wavenum = k + 1;
          if (k < 15) await new Promise(r => setTimeout(r, 7000));
        }
      } catch (e) { console.log('LOOP ERR ' + e); }
    })();
  </script></body></html>`;
  await page.setContent(html);
  const start = Date.now();
  while (Date.now() - start < 150000) {
    const w = await page.evaluate(() => window.wavenum);
    if (w >= 16) break;
    await new Promise(r => setTimeout(r, 3000));
  }
  console.log('final wave =', await page.evaluate(() => window.wavenum));
  for (const e of ipLog) console.log(e.ip.padEnd(12), e.path);
  const set = [...new Set(ipLog.map(e => e.ip))];
  console.log('distinct IPs:', set.join(','));
  await browser.close();
})().catch(e => { console.error('FAIL:', e.message.split('\n')[0]); process.exit(1); });
